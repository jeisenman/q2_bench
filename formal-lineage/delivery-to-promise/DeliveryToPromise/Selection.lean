import DeliveryToPromise.Report

/-
Downloader selection, outside the D2P transform but applied to its inputs.

Sources (di-pipelines fd9d9b74b53946150a01ed68fb87e4ffa4b7bc1e):
* `ds-jobs/src/datascience_jobs/dataset_downloader/downloaders/spark_dataset_downloader_helpers.py`
  (sha256 94141ff3…), cited `spark_dl.py:LINE`;
* `.../pandas_dataset_downloader_helpers.py` (sha256 3620f138…), cited `pandas_dl.py:LINE`.

Version ordering is lexical on the minor-version *string*, as in the source:
"9" > "10". This is reproduced, not endorsed.
-/
namespace D2P

/-! ## Spark minor-version selection (`spark_dl.py:46-89`) -/

/-- `substr(2, length-1)`, then `substring_index(.., '.', 1)` and `(.., '.', -1)`. -/
def sparkVersionParts (v : String) : String × String :=
  let parts := (v.drop 1).splitOn "."
  (parts.headD "", parts.getLastD "")

def sparkLatestMinor {α} (version : α → Option String) (idCols : List (α → Option Atom))
    (major : Option Nat) (minor : Option Nat) (xs : List α) : Except String (List α) := do
  if major.isNone && minor.isSome then throw "ValueError: minor without major"
  if (major.isNone || minor.isNone) && idCols.isEmpty then throw "ValueError: id_cols required"
  let some mj := major | throw "ValueError: major_version cannot be None"
  let parts := fun x => (version x).map sparkVersionParts
  let sameMajor := filter3 (fun x => eq3 ((parts x).map (·.1)) (some (toString mj))) xs
  match minor with
  | none => pure (rankTop maxS (fun x => idCols.map (· x)) (fun x => (parts x).map (·.2)) sameMajor)
  | some m => pure (filter3 (fun x => eq3 ((parts x).map (·.2)) (some (toString m))) sameMajor)

/-! ## Pandas minor-version selection (`pandas_dl.py:86-123`) -/

/-- `str.replace('v', '')` then `str.split('.', n=1)`: (major, minor or NaN). -/
def pandasVersionParts (v : String) : String × Option String :=
  match (v.replace "v" "").splitOn "." with
  | [] => ("", none)
  | [a] => (a, none)
  | a :: rest => (a, some (".".intercalate rest))

def pandasLatestMinor {α} (version : α → Option String) (idCols : List (α → Option Atom))
    (major : Option Nat) (minor : Option Nat) (xs : List α) : Except String (List α) := do
  -- expand=True yields no column 1 unless some value contains '.'
  let hasDot : α → Bool := fun x => match version x with
    | some v => decide (((v.replace "v" "").splitOn ".").length > 1)
    | none => false
  if !(xs.any hasDot) then
    throw "KeyError: 1"
  if major.isNone && minor.isSome then throw "ValueError: minor without major"
  if (major.isNone || minor.isNone) && idCols.isEmpty then throw "ValueError: id_cols required"
  let some mj := major | throw "ValueError: major_version cannot be None"
  let parts := fun x => (version x).map pandasVersionParts
  let sameMajor := filter3 (fun x => eq3 ((parts x).map (·.1)) (some (toString mj))) xs
  -- rank: dense rank DESC per group (dropna=False), NaN sorted last
  match minor with
  | none => pure (rankTop maxS (fun x => idCols.map (· x)) (fun x => (parts x).bind (·.2)) sameMajor)
  | some m => pure (filter3 (fun x => eq3 ((parts x).bind (·.2)) (some (toString m))) sameMajor)

/-! ## As-of filtering (`spark_dl.py:92-117`, `pandas_dl.py:126-157`) -/

/-- A run timestamp: date and seconds of day (UTC). -/
structure Stamp where
  date : Date
  secs : Nat
  deriving DecidableEq, Repr

def Stamp.le (a b : Stamp) : Bool := a.date.day < b.date.day || (a.date.day == b.date.day && a.secs ≤ b.secs)

/-- DI_TIMESTAMP_FORMAT `%Y%m%d-%H%M%S`. -/
def Stamp.diTimestamp (s : Stamp) : String :=
  toString s.date.yyyymmdd ++ "-" ++ pad 2 (s.secs / 3600) ++ pad 2 ((s.secs / 60) % 60) ++ pad 2 (s.secs % 60)

def sparkAsOf {α} (dateCol : String) (get : α → Cell) (run : Stamp) (xs : List α) : Except String (List α) :=
  if dateCol == "DatePartition" then
    .ok (filter3 (fun x => match get x with
      | .int i => some (decide (i ≤ run.date.yyyymmdd))
      | _ => none) xs)
  else if dateCol == "WriteTimePartition" then
    .ok (filter3 (fun x => match get x with
      | .str s => some (decide (s ≤ run.diTimestamp))
      | _ => none) xs)
  else if dateCol == "NonTimeSeries" then .ok xs
  else .error "ValueError: date_col"

/-- `pd.to_datetime(.., format=...)`: strict digits; NA becomes NaT. -/
def pandasParseStamp (dateCol : String) : Cell → Except String (Option Stamp)
  | .null => .ok none
  | .str s =>
    if dateCol == "DatePartition" then
      match yyyymmddToDate s with
      | some d => .ok (some ⟨d, 0⟩)
      | none => .error "ValueError: time data does not match format"
    else
      match s.splitOn "-" with
      | [d, t] =>
        match yyyymmddToDate d, (if t.length == 6 then digitsVal? t else none) with
        | some d, some t =>
          let h := t / 10000
          let mi := (t / 100) % 100
          let se := t % 100
          if h ≤ 23 && mi ≤ 59 && se ≤ 59 then .ok (some ⟨d, (h * 3600 + mi * 60 + se).toNat⟩)
          else .error "ValueError: time data does not match format"
        | _, _ => .error "ValueError: time data does not match format"
      | _ => .error "ValueError: time data does not match format"
  | _ => .error "unmodelled to_datetime input"

def pandasAsOf {α} (dateCol : String) (get : α → Cell) (run : Stamp) (xs : List α) : Except String (List α) :=
  if dateCol == "NonTimeSeries" then .ok xs
  else if dateCol == "DatePartition" || dateCol == "WriteTimePartition" then do
    let stamped ← xs.mapM (fun x => (pandasParseStamp dateCol (get x)).map (fun s => (x, s)))
    -- NaT <= t is False
    pure ((stamped.filter (fun (_, s) => match s with | some s => s.le run | none => false)).map (·.1))
  else .error "ValueError: date_col"

end D2P

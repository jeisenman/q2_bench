/-
Proleptic Gregorian dates as days since 1970-01-01 (Spark DateType), plus the
string parsers and formatters the job depends on. Everything here is ANSI-off
Spark / pandas 2.2 behaviour restricted to the forms listed on each function.
-/
namespace D2P

structure Date where
  day : Int
  deriving DecidableEq, Repr, Inhabited, Ord

instance : LT Date := ⟨fun a b => a.day < b.day⟩
instance : LE Date := ⟨fun a b => a.day ≤ b.day⟩
instance (a b : Date) : Decidable (a < b) := inferInstanceAs (Decidable (a.day < b.day))
instance (a b : Date) : Decidable (a ≤ b) := inferInstanceAs (Decidable (a.day ≤ b.day))

def isLeap (y : Int) : Bool := (y % 4 == 0 && y % 100 != 0) || y % 400 == 0

def daysInMonth (y m : Int) : Int :=
  if m == 2 then (if isLeap y then 29 else 28)
  else if m == 4 || m == 6 || m == 9 || m == 11 then 30 else 31

/-- H. Hinnant's days_from_civil; Lean `Int` division is Euclidean. -/
def daysFromCivil (y m d : Int) : Int :=
  let y := if m ≤ 2 then y - 1 else y
  let era := y / 400
  let yoe := y - era * 400
  let mp := (m + 9) % 12
  let doy := (153 * mp + 2) / 5 + d - 1
  let doe := yoe * 365 + yoe / 4 - yoe / 100 + doy
  era * 146097 + doe - 719468

def civilFromDays (z : Int) : Int × Int × Int :=
  let z := z + 719468
  let era := z / 146097
  let doe := z - era * 146097
  let yoe := (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365
  let y := yoe + era * 400
  let doy := doe - (365 * yoe + yoe / 4 - yoe / 100)
  let mp := (5 * doy + 2) / 153
  let d := doy - (153 * mp + 2) / 5 + 1
  let m := if mp < 10 then mp + 3 else mp - 9
  (if m ≤ 2 then y + 1 else y, m, d)

def mkDate? (y m d : Int) : Option Date :=
  if 1 ≤ m && m ≤ 12 && 1 ≤ d && d ≤ daysInMonth y m then some ⟨daysFromCivil y m d⟩ else none

def Date.ymd (d : Date) : Int × Int × Int := civilFromDays d.day

def Date.addDays (d : Date) (n : Int) : Date := ⟨d.day + n⟩

/-- Spark `datediff(end, start)`. -/
def datediff : Option Date → Option Date → Option Int
  | some e, some s => some (e.day - s.day)
  | _, _ => none

/-- Spark `date_add(d, n)`. -/
def dateAdd (d : Option Date) (n : Int) : Option Date := d.map (·.addDays n)

/-- Spark `add_months`: LocalDate.plusMonths, clamping the day to month end. -/
def addMonths : Option Date → Option Int → Option Date
  | some d, some n =>
    let (y, m, dd) := d.ymd
    let total := y * 12 + (m - 1) + n
    let y' := total / 12
    let m' := total % 12 + 1
    some ⟨daysFromCivil y' m' (min dd (daysInMonth y' m'))⟩
  | _, _ => none

/-! ## Parsing helpers -/

def digitsVal? (s : String) : Option Int :=
  if s.length > 0 && s.all Char.isDigit then some s.toNat! else none

def pad (w : Nat) (n : Int) : String :=
  let s := toString n.natAbs
  (if n < 0 then "-" else "") ++ String.mk (List.replicate (w - s.length) '0') ++ s

/--
Spark `to_date(string)` (ANSI off): after trimming, `yyyy`, `yyyy-[m]m` or
`yyyy-[m]m-[d]d`, optionally followed by `' '` or `'T'` and anything. Anything
else, or an impossible calendar day, is NULL. Years other than four digits are
not modelled and map to NULL.
-/
def sparkToDate (raw : String) : Option Date :=
  let s := raw.trim
  let datePart := (s.splitOn " ").headD "" |>.splitOn "T" |>.headD ""
  match datePart.splitOn "-" with
  | [y] => if y.length == 4 then (digitsVal? y).bind (fun y => mkDate? y 1 1) else none
  | [y, m] =>
    if y.length == 4 && 1 ≤ m.length && m.length ≤ 2 then
      match digitsVal? y, digitsVal? m with
      | some y, some m => mkDate? y m 1
      | _, _ => none
    else none
  | [y, m, d] =>
    if y.length == 4 && 1 ≤ m.length && m.length ≤ 2 && 1 ≤ d.length && d.length ≤ 2 then
      match digitsVal? y, digitsVal? m, digitsVal? d with
      | some y, some m, some d => mkDate? y m d
      | _, _, _ => none
    else none
  | _ => none

/-- Spark `to_date(x, 'yyyyMMdd')` on an 8-digit string. -/
def yyyymmddToDate (s : String) : Option Date :=
  if s.length == 8 then
    match digitsVal? (s.take 4), digitsVal? ((s.drop 4).take 2), digitsVal? (s.drop 6) with
    | some y, some m, some d => mkDate? y m d
    | _, _, _ => none
  else none

/-- `to_date(cast(DatePartition as string), 'yyyyMMdd')` for an integer partition. -/
def partitionToDate (p : Option Int) : Option Date :=
  p.bind (fun n => if n < 0 then none else yyyymmddToDate (toString n))

def Date.iso (d : Date) : String :=
  let (y, m, dd) := d.ymd
  pad 4 y ++ "-" ++ pad 2 m ++ "-" ++ pad 2 dd

def Date.yyyymmdd (d : Date) : Int :=
  let (y, m, dd) := d.ymd
  y * 10000 + m * 100 + dd

end D2P

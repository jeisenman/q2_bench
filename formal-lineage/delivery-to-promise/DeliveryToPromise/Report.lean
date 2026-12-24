import DeliveryToPromise.Pipeline

/-
DeliveryToPromise report v2.2: the Pandas job.

Source: di-pipelines fd9d9b74b53946150a01ed68fb87e4ffa4b7bc1e,
`ds-jobs/src/datascience_jobs/jobs/reports/delivery_to_promise/delivery_to_promise_report.py`
(sha256 ecb572b81257f09cd67762fc8fccf0bea8bae8ba9ae880f290f562d52f7237c4),
cited as `report.py:LINE`; formats from `ds-jobs/src/datascience_jobs/utils/format.py:8-9`.

Pandas frames are lists of rows; a row is an association list of column name to
`Cell`. The dtype of LastRaRunDate is explicit because `astype(str)` depends on it.
-/
namespace D2P

inductive Cell where
  | null
  | str (s : String)
  | num (f : Float)
  | int (i : Int)
  | date (d : Date)
  | bool (b : Bool)
  deriving Repr, Inhabited

abbrev PRow := List (String × Cell)

def PRow.get? (r : PRow) (c : String) : Option Cell := (r.find? (·.1 == c)).map (·.2)

/-- dtype of the LastRaRunDate column when the report reads it. -/
inductive RaDtype where
  | int64     -- pandas nullable Int64
  | float64
  | object
  deriving Repr, DecidableEq, Inhabited

/-- FINAL_COLS (`report.py:37-88`), in order. -/
def FINAL_COLS : List (String × String) :=
  [ ("RelationshipName", "Relationship Name"), ("RelationshipOwner", "Relationship Owner"),
    ("RelationshipOwnerRegion", "Relationship Owner Region"), ("DepositType", "Deposit Type"),
    ("LastRaRunDate", "Last RA Run Date"),
    ("LastCoreBalancePerDepositType", "Last Core Balance Per Deposit Type"),
    ("LastCoreBalanceAllDeposits", "Last Core Balance All Deposits"),
    ("OpportunityName", "Opportunity Name"), ("OpportunityOwner", "Opportunity Owner"),
    ("OpportunityOwnerRegion", "Opportunity Owner Region"),
    ("OpportunityLastModified", "Opportunity Last Modified"),
    ("OpportunityCloseDate", "Opportunity Close Date"),
    ("OppLoanCommitment", "Opportunity Loan Commitment"),
    ("OppDepositsPromised", "Opportunity Deposits Promised"),
    ("OppOtherIncomePromised", "Opportunity Other Income Promised"),
    ("OppDepositsPromisedAllTypes", "Opportunity Deposits Promised All Types"),
    ("OpportunityRoe", "Opportunity ROE"), ("OpportunityTargetRoe", "Opportunity Target ROE"),
    ("OpportunityAverageEquity", "Opportunity Average Equity"),
    ("OpportunityLoanOnlyRoe", "Opportunity Loan Only ROE"),
    ("OpportunityLoanOnlyTargetRoe", "Opportunity Loan Only Target ROE"),
    ("OpportunityLoanOnlyAverageEquity", "Opportunity Loan Only Average Equity"),
    ("RelationshipGuid", "Relationship Id"), ("OpportunityId", "Opportunity Id"),
    ("DeliveryWindowStart", "Delivery Window Start"), ("StartingBalance", "Starting Balance"),
    ("AvgBalance6", "Average Balance 6"), ("MaxBalance6", "Max Balance 6"),
    ("EndingBalance6", "Ending Balance 6"), ("DeliveryWindowEnd6", "Delivery Window End 6"),
    ("AvgBalance12", "Average Balance 12"), ("MaxBalance12", "Max Balance 12"),
    ("EndingBalance12", "Ending Balance 12"), ("DeliveryWindowEnd12", "Delivery Window End 12"),
    ("AvgBalance24", "Average Balance 24"), ("MaxBalance24", "Max Balance 24"),
    ("EndingBalance24", "Ending Balance 24"), ("DeliveryWindowEnd24", "Delivery Window End 24"),
    ("AvgBalance36", "Average Balance 36"), ("MaxBalance36", "Max Balance 36"),
    ("EndingBalance36", "Ending Balance 36"), ("DeliveryWindowEnd36", "Delivery Window End 36"),
    ("RelationshipStrategicRoeIfWeWin", "Relationship Strategic ROE If We Win"),
    ("RelationshipFtpRoeIfWeWin", "Relationship FTP ROE If We Win"),
    ("RelationshipStrategicAverageEquityIfWeWin", "Relationship Strategic Average Equity If We Win"),
    ("RelationshipFtpAverageEquityIfWeWin", "Relationship FTP Average Equity If We Win"),
    ("RelationshipStrategicRoe", "Relationship Strategic Roe"),
    ("RelationshipFtpRoe", "Relationship Ftp Roe"),
    ("OpportunityOwnerEmail", "Opportunity Owner Email"),
    ("RelationshipOwnerEmail", "Relationship Owner Email") ]

/-! ## Python `strptime(x, "%Y%m%d")` and `strftime` -/

/-- Regex alternatives of `_strptime` for `%m` and `%d`, in engine order. -/
def monthAlts (s : List Char) : List (Nat × List Char) :=
  let d := Char.isDigit
  [ (match s with | '1' :: c :: r => if c == '0' || c == '1' || c == '2' then some (10 + (c.toNat - 48), r) else none | _ => none),
    (match s with | '0' :: c :: r => if d c && c != '0' then some (c.toNat - 48, r) else none | _ => none),
    (match s with | c :: r => if d c && c != '0' then some (c.toNat - 48, r) else none | _ => none) ].filterMap id

def dayAlts (s : List Char) : List (Nat × List Char) :=
  let d := Char.isDigit
  [ (match s with | '3' :: c :: r => if c == '0' || c == '1' then some (30 + (c.toNat - 48), r) else none | _ => none),
    (match s with | a :: c :: r => if (a == '1' || a == '2') && d c then some ((a.toNat - 48) * 10 + (c.toNat - 48), r) else none | _ => none),
    (match s with | '0' :: c :: r => if d c && c != '0' then some (c.toNat - 48, r) else none | _ => none),
    (match s with | c :: r => if d c && c != '0' then some (c.toNat - 48, r) else none | _ => none),
    (match s with | ' ' :: c :: r => if d c && c != '0' then some (c.toNat - 48, r) else none | _ => none) ].filterMap id

/-- `datetime.strptime(x, "%Y%m%d")`: the regex engine takes the first
alternative combination that matches; leftover input or an impossible date is a
ValueError. -/
def pyStrptimeYmd (x : String) : Except String Date :=
  match x.toList with
  | a :: b :: c :: e :: rest =>
    if [a, b, c, e].all Char.isDigit then
      let y : Int := String.toNat! (String.mk [a, b, c, e])
      let firstMatch := (monthAlts rest).findSome? (fun (m, r) => (dayAlts r).head?.map (fun (d, r') => (m, d, r')))
      match firstMatch with
      | none => .error "ValueError: does not match format"
      | some (m, d, r') =>
        if !r'.isEmpty then .error "ValueError: unconverted data remains"
        else match mkDate? y m d with
          | some dt => .ok dt
          | none => .error "ValueError: day is out of range"
    else .error "ValueError: does not match format"
  | _ => .error "ValueError: does not match format"

/-- `Series.astype(str)` for the dtypes in scope. Float text only needs to show
that it never parses as `%Y%m%d` (it always has '.', 'e', 'nan' or 'inf'). -/
def astypeStr : RaDtype → Cell → String
  | .int64, .null => "<NA>"
  | .int64, .int i => toString i
  | .float64, .null => "nan"
  | .object, .null => "None"
  | _, .str s => s
  | _, .int i => toString i
  | _, .num f => toString f
  | _, .date d => d.iso
  | _, .bool b => if b then "True" else "False"

/-- `report.py:112-115`. -/
def formatRaRunDate (dtype : RaDtype) (c : Cell) : Except String Cell :=
  let x := astypeStr dtype c
  if x == "<NA>" then .ok .null else (pyStrptimeYmd x).map (fun d => .str d.iso)

/-! ## `pd.to_datetime(...).dt.strftime("%Y-%m-%d %I:%M:%S %p")` (`report.py:107-109`) -/

/-- ISO strings `YYYY-MM-DD` with optional `[ T]HH:MM:SS[.fraction]`; naive only. -/
def pdToDatetime (s : String) : Except String (Date × Nat) :=
  let (dpart, tpart) := match s.splitOn " " with
    | [d, t] => (d, some t)
    | [d] => match d.splitOn "T" with
      | [d, t] => (d, some t)
      | _ => (d, none)
    | _ => (s, none)
  let date? : Option Date := match dpart.splitOn "-" with
    | [y, m, d] => if y.length == 4 && m.length == 2 && d.length == 2 then
        match digitsVal? y, digitsVal? m, digitsVal? d with
        | some y, some m, some d => mkDate? y m d
        | _, _, _ => none
      else none
    | _ => none
  match date?, tpart with
  | none, _ => .error "DateParseError"
  | some dt, none => .ok (dt, 0)
  | some dt, some t =>
    match (t.splitOn ".").headD "" |>.splitOn ":" with
    | [h, mi, se] =>
      match digitsVal? h, digitsVal? mi, digitsVal? se with
      | some h, some mi, some se =>
        if h > 23 || mi > 59 || se > 59 then .error "DateParseError"
        else .ok (dt, (h * 3600 + mi * 60 + se).toNat)
      | _, _, _ => .error "DateParseError"
    | _ => .error "DateParseError"

def clientTimestamp (dt : Date) (secs : Nat) : String :=
  let h := secs / 3600
  let h12 := if h % 12 == 0 then 12 else h % 12
  dt.iso ++ " " ++ pad 2 h12 ++ ":" ++ pad 2 ((secs / 60) % 60) ++ ":" ++ pad 2 (secs % 60) ++
    (if h < 12 then " AM" else " PM")

def formatLastModified : Cell → Except String Cell
  | .null => .ok .null
  | .str s => (pdToDatetime s).map (fun (d, t) => .str (clientTimestamp d t))
  | .date d => .ok (.str (clientTimestamp d 0))
  | _ => .error "unmodelled to_datetime input"

def updateCol (c : String) (f : Cell → Except String Cell) (r : PRow) : Except String PRow :=
  match r.get? c with
  | none => .error ("KeyError: " ++ c)
  | some v => (f v).map (fun v' => r.map (fun (k, x) => if k == c then (k, v') else (k, x)))

/-- `pandas_select_and_rename_columns` (`helpers.py:1550-1569`). -/
def selectRename (cols : List (String × String)) (r : PRow) : Except String PRow :=
  cols.mapM (fun (old, new) => match r.get? old with
    | some v => .ok (new, v)
    | none => .error ("KeyError: " ++ old))

/-- `DeliveryToPromise.run` of the report (`report.py:94-129`). `none` input is a
missing required dataset. The input's version selection is not modelled. -/
def runReport (dtype : RaDtype) (input : Option (List PRow)) : Job (List PRow) := do
  let some rows := input | throw (.exit "missing required dataset")
  let rows ← (rows.mapM (updateCol "OpportunityLastModified" formatLastModified)).mapError .error
  let rows ← (rows.mapM (updateCol "LastRaRunDate" (formatRaRunDate dtype))).mapError .error
  let out ← (rows.mapM (selectRename FINAL_COLS)).mapError .error
  if out.length == 0 then throw (.exit "empty report")
  pure out

/-! ## DeliveryToPromiseData row as the report reads it -/

def oS : Option String → Cell | some s => .str s | none => .null
def oF : Option Float → Cell | some f => .num f | none => .null
def oI : Option Int → Cell | some i => .int i | none => .null
def oD : Option Date → Cell | some d => .date d | none => .null

/-- The 50 report source columns of one D2P output row; LastRaRunDate is Int64. -/
def outToPandas (o : Out) : PRow :=
  let opp := o.row.tl.opp
  let ra := o.row.ra
  let core := o.row.core
  [ ("RelationshipName", oS (ra.bind (·.relationshipName))),
    ("RelationshipOwner", oS (ra.bind (·.ownerName))),
    ("RelationshipOwnerRegion", oS (ra.bind (·.regionName))),
    ("DepositType", oS o.row.tl.depositType),
    ("LastRaRunDate", oI (core.bind (·.lastRaRunDate))),
    ("LastCoreBalancePerDepositType", oF (core.bind (·.lastCoreBalancePerDepositType))),
    ("LastCoreBalanceAllDeposits", oF (core.bind (·.lastCoreBalanceAllDeposits))),
    ("OpportunityName", oS opp.opportunityName), ("OpportunityOwner", oS opp.opportunityOwner),
    ("OpportunityOwnerRegion", oS (o.row.owner.bind (·.opportunityOwnerRegion))),
    ("OpportunityLastModified", oS opp.opportunityLastModified),
    ("OpportunityCloseDate", oD opp.opportunityCloseDate),
    ("OppLoanCommitment", oF opp.oppLoanCommitment),
    ("OppDepositsPromised", .num o.row.tl.oppDepositsPromised),
    ("OppOtherIncomePromised", oF opp.oppOtherIncomePromised),
    ("OppDepositsPromisedAllTypes", oF opp.oppDepositsPromisedAllTypes),
    ("OpportunityRoe", oF opp.opportunityRoe), ("OpportunityTargetRoe", oF opp.opportunityTargetRoe),
    ("OpportunityAverageEquity", oF opp.opportunityAverageEquity),
    ("OpportunityLoanOnlyRoe", oF opp.opportunityLoanOnlyRoe),
    ("OpportunityLoanOnlyTargetRoe", oF opp.opportunityLoanOnlyTargetRoe),
    ("OpportunityLoanOnlyAverageEquity", oF opp.opportunityLoanOnlyAverageEquity),
    ("RelationshipGuid", oS opp.relationshipGuid), ("OpportunityId", oS opp.opportunityId),
    ("DeliveryWindowStart", oD (o.start.bind (·.deliveryWindowStart))),
    ("StartingBalance", oF (o.start.bind (·.startingBalance))),
    ("AvgBalance6", oF o.w6.avg), ("MaxBalance6", oF o.w6.max),
    ("EndingBalance6", oF o.w6.ending), ("DeliveryWindowEnd6", oD o.w6.windowEnd),
    ("AvgBalance12", oF o.w12.avg), ("MaxBalance12", oF o.w12.max),
    ("EndingBalance12", oF o.w12.ending), ("DeliveryWindowEnd12", oD o.w12.windowEnd),
    ("AvgBalance24", oF o.w24.avg), ("MaxBalance24", oF o.w24.max),
    ("EndingBalance24", oF o.w24.ending), ("DeliveryWindowEnd24", oD o.w24.windowEnd),
    ("AvgBalance36", oF o.w36.avg), ("MaxBalance36", oF o.w36.max),
    ("EndingBalance36", oF o.w36.ending), ("DeliveryWindowEnd36", oD o.w36.windowEnd),
    ("RelationshipStrategicRoeIfWeWin", oF opp.relationshipStrategicRoeIfWeWin),
    ("RelationshipFtpRoeIfWeWin", oF opp.relationshipFtpRoeIfWeWin),
    ("RelationshipStrategicAverageEquityIfWeWin", oF opp.relationshipStrategicAverageEquityIfWeWin),
    ("RelationshipFtpAverageEquityIfWeWin", oF opp.relationshipFtpAverageEquityIfWeWin),
    ("RelationshipStrategicRoe", oF (ra.bind (·.strategicRoe))),
    ("RelationshipFtpRoe", oF (ra.bind (·.ftpRoe))),
    ("OpportunityOwnerEmail", oS opp.opportunityOwnerEmail),
    ("RelationshipOwnerEmail", oS (ra.bind (·.ownerEmail))) ]

/-- Composed reporting path: D2P job, then report job. An early exit or error
in the D2P job means the report's required input is missing. -/
def reportingPath (picks : Picks) (today : Date) (inp : Inputs) : Job (List PRow) :=
  match runD2P picks today inp with
  | .ok rows => runReport .int64 (some (rows.map outToPandas))
  | .error (.exit _) => runReport .int64 none
  | .error (.error e) => .error (.error e)

end D2P

import DeliveryToPromise.Selection

/-
Stages around the D2P transform that the synthetic suite exercises.
All sources at di-pipelines fd9d9b74b53946150a01ed68fb87e4ffa4b7bc1e:
* writer cast: `ds-jobs/src/datascience_jobs/dataset_uploader/uploaders/spark_dataset_uploader.py:59-66`
  (sha256 0ff0b36e…);
* dispatch: `ds-jobs/src/datascience_jobs/jobs/dispatch/library_datafeeds_v2.py:51-172` (sha256 a1bc1e4c…);
* RA runner: `ds-jobs/src/datascience_jobs/jobs/data/ra/utils/ra_job_template.py` (sha256 89f984ec…);
* snapshot runner: `ds-jobs/src/datascience_jobs/runner/derived.py` (sha256 b79d4418…);
* History: `ds-jobs/src/datascience_jobs/jobs/data/account_level_opportunities/account_level_opportunities_history_event_bus.py`
  (sha256 b79403e9…);
* treasury assumptions: `ds-jobs/src/datascience_jobs/jobs/data/products/core_treasury_product_assumptions_data.py`
  (sha256 91166f09…).
These are function-level models; none is composed with the D2P transform.
-/
namespace D2P

/-! ## Writer `_select_and_cast_dtypes` to `int` (`spark_dataset_uploader.py:59-66`) -/

/-- Spark `cast(string as int)`: trimmed `[+-]digits`, with a `.digits`
fraction truncated when ANSI is off; out-of-range or malformed is NULL (ANSI
off) or an error (ANSI on). Exponents and other forms are not modelled. -/
def sparkCastInt (ansi : Bool) (raw : String) : Except String (Option Int) :=
  let s := raw.trim
  let (neg, body) := if s.startsWith "-" then (true, s.drop 1) else if s.startsWith "+" then (false, s.drop 1) else (false, s)
  let (ip, frac) := match body.splitOn "." with
    | [a] => (a, none)
    | [a, b] => (a, some b)
    | _ => ("", none)
  let fracOk := match frac with
    | none => true
    | some f => !ansi && f.all Char.isDigit
  let bad : Except String (Option Int) := if ansi then .error "NumberFormatException" else .ok none
  match digitsVal? ip with
  | some n =>
    let v := if neg then -n else n
    if fracOk && -2147483648 ≤ v && v ≤ 2147483647 then .ok (some v) else bad
  | none => bad

/-- `df.select(columns)` then the cast; an absent column is an AnalysisException. -/
def writerSelectCast (ansi : Bool) (value : Option (Option String)) : Except String (Option Int) :=
  match value with
  | none => .error "AnalysisException"
  | some none => .ok none
  | some (some s) => sparkCastInt ansi s

/-! ## Client dispatch (`library_datafeeds_v2.py:51-172`) -/

structure DispatchEnv where
  /-- clock − window_start, in microseconds (Python timedelta resolution). -/
  ageMicros : Int
  backfill : Bool
  outputResource : Bool
  sourceFiles : Nat

inductive DispatchOutcome where
  | written | exit | error
  deriving DecidableEq, Repr

/-- Returns the outcome and the distinct target paths written. -/
def dispatch (e : DispatchEnv) : DispatchOutcome × List String :=
  let old := decide (e.ageMicros > 48 * 3600 * 1000000)   -- :59
  if !e.outputResource then (.exit, [])                    -- :76-79
  else if e.sourceFiles == 0 then (.exit, [])               -- :134-135
  else if e.sourceFiles > 1 then (.error, [])               -- :137-138
  else
    let hist := ["history"]                                 -- :148-154
    if e.backfill || old then (.written, hist)              -- :158-164
    else (.written, hist ++ ["latest"])                     -- :166-172

/-! ## RA runner (`ra_job_template.py`) -/

def LAST_V2_RA_RUN : Int := 20221115

/-- `validate_distinctness` (`:306-334`): countDistinct skips rows with a NULL
key component; the fallback `drop_duplicates(id_cols)` does not. -/
def validateDistinctness {α} (ids : α → Key) (xs : List α) : Except String (List α) :=
  let nRows := xs.length
  let nUnique := (distinct ((xs.map ids).filter (fun k => k.all Option.isSome))).length
  if nRows == nUnique then .ok xs
  else if nRows == (distinct (xs.map ids)).length then .ok xs
  else .error "DataValidationError"

structure RaRow where
  key : Option String
  datePartition : Option Int
  score : Option Int
  deriving DecidableEq, Repr

/-- `deterministically_remove_duplicates` (`:336-371`) with select_cols =
(Key, DatePartition, Score) and distinct_value_cols = (Score). NULL partitions
satisfy neither branch and disappear. -/
def deterministicDedup (xs : List RaRow) : List RaRow :=
  let pre := filter3 (fun (r : RaRow) => lt3 r.datePartition (some LAST_V2_RA_RUN)) xs
  let post := filter3 (fun (r : RaRow) => le3 (some LAST_V2_RA_RUN) r.datePartition) xs
  rankTop maxI (fun (r : RaRow) => [kS r.key]) (fun (r : RaRow) => r.score) (distinct pre) ++ post

structure RunRow where
  datePartition : Option Int
  raRunId : Option String
  versionPartition : Option String
  deriving DecidableEq, Repr

def runClause (p d : RunRow) : Bool3 :=
  and3 (eq3 p.datePartition d.datePartition)
    (or3 (or3 (eq3 p.raRunId d.raRunId) (some d.raRunId.isNone)) (some p.raRunId.isNone))

/-- `_identify_new_run_partitions_to_add_update` (`:453-500`). -/
def identifyNewRunPartitions (primary sink : List RunRow) : List RunRow × List RunRow :=
  let sinkDR := distinct (sink.map (fun (d : RunRow) => ({ d with versionPartition := none } : RunRow)))
  let active := leftAnti runClause primary sinkDR
  let replaced := distinct (leftAnti (fun d p => runClause p d) (distinct sink) (distinct primary))
  (active, replaced)

structure SinkRow where
  datePartition : Option Int
  versionPartition : Option String
  processedWindowStart : Option String
  deriving DecidableEq, Repr

def isin (x : Option Int) (xs : List Int) : Bool3 := x.map (fun v => xs.contains v)

/-- `set_partitions` (`:540-655`) without forced replay. `generate_date_partitions`
is supplied as lists of dates for primary and derived storage. -/
def setPartitions (primary : List RunRow) (sink : Option (List RunRow × List SinkRow))
    (windowStart : String) (cap : Option Nat) (primaryDates derivedDates : List Int) : List RunRow :=
  let rerun : List SinkRow := match sink with
    | some (_, s) => filter3 (fun (r : SinkRow) => eq3 r.processedWindowStart (some windowStart)) s
    | none => []
  if rerun.length > 0 then
    let dates := (distinct (rerun.map (fun (r : SinkRow) => r.datePartition))).filterMap id
    filter3 (fun r => isin r.datePartition dates) primary
  else
    let (active, derived) := match sink with
      | some (runs, s) =>
        if s.length > 0 then
          let (a, replaced) := identifyNewRunPartitions primary runs
          let replacedDates := replaced.filterMap (fun (r : RunRow) => r.datePartition)
          (a, derivedDates.filter (fun d => !replacedDates.contains d))
        else (primary, [])
      | none => (primary, [])
    let unprocessed := (distinct (primaryDates.filter (fun d => !derived.contains d))).mergeSort (fun a b => a ≥ b)
    let chosen := unprocessed.take (cap.getD unprocessed.length)
    filter3 (fun r => isin r.datePartition chosen) active

/-! ## Opportunity snapshot runner (`derived.py`) -/

structure SnapRow where
  opportunityId : Option String
  datePartition : Option Int
  accountId : Option String
  marker : Option String
  deriving DecidableEq, Repr

/-- `OpportunitiesSnapshotRunner.get_latest_entry_by_date` (`derived.py:919-959`):
keep every row sharing its opportunity's latest DatePartition. NULL dates sort
last in pandas and hash by identity in Python; only non-NULL dates are claimed. -/
def snapshotLatest (xs : List SnapRow) : List SnapRow :=
  xs.filter (fun r =>
    let g := (xs.filter (·.opportunityId == r.opportunityId)).map (·.datePartition)
    let latest := if g.any Option.isNone then none else maxI g
    r.datePartition == latest)

/-- `ParquetSnapshotRunner.resolve_change_data` (`derived.py:823-846`), keyed on
OpportunityId. -/
def resolveChangeData (prior changes : List SnapRow) : List SnapRow :=
  let keys := changes.map (·.opportunityId)
  prior.filter (fun r => !keys.contains r.opportunityId) ++ changes

/-! ## Opportunity History helpers (`history_event_bus.py`) -/

structure Scenario where
  isPipelineScenario : Option Bool
  scenarioType : Option String
  deriving DecidableEq, Repr

/-- `get_scenario_level_fields` for `Scenarios` (`:575-625`): explode, derive
ScenarioType, keep Pipeline/Competitive/Alternative. -/
def scenarioLevel (rows : List (Option (List Scenario))) : List Scenario :=
  let exploded := (explode id rows).map (·.2)
  let typed := exploded.map (fun s =>
    let t := if isTrue s.isPipelineScenario then some "Pipeline" else none
    (s, t.orElse (fun _ => s.scenarioType)))
  (filter3 (fun (_, t) => t.map (fun v => ["Pipeline", "Competitive", "Alternative"].contains v)) typed).map (·.1)

/-- `get_account_level_fields` (`:628-650`): one row per array element. -/
def accountLevel {β} (rows : List (Option (List β))) : List β := (explode id rows).map (·.2)

/-- `get_scenarios_with_no_accounts` (`:877-889`): `size(col) == 0`. With ANSI
off Spark's legacy `size(NULL)` is -1, so NULL arrays are not "empty". -/
def scenariosWithNoAccounts {β} (rows : List (Option (List β))) : List (Option (List β)) :=
  filter3 (fun r => some ((match r with | some l => (l.length : Int) | none => -1) == 0)) rows

/-- `if <dataset> is not None` branches (`:1094`, `:1112`, `:1120`). -/
def optionalBranch {β} (dataset : Option β) : Bool := dataset.isSome

/-! ## Core treasury product assumptions (`core_treasury_product_assumptions_data.py:33-88`) -/

structure Recurring where
  id : Option String
  upperRangeLimit : Option Float
  defaultUnitPrice : Option Float
  perUnitCost : Option Float
  deriving Repr

structure CostTier where
  id : Option String
  perUnitCost : Option Float
  deriving Repr

structure TreasuryAssumption where
  productId : Option String := none
  productName : Option String := none
  serviceCode : Option String := none
  productFamilyGuid : Option String := none
  effectiveDate : Option String := none
  isDeleted : Option Bool := none
  isEnabled : Option Bool := none
  productAssumptionSetId : Option String := none
  recurringSettings : Option (List Recurring) := none
  costTiers : Option (List CostTier) := none
  deriving Repr

/-- Output row with doubles keyed by Spark's double ordering for `distinct()`. -/
abbrev TreasuryOut :=
  Option String × Option String × Option String × Option String × Option String × Option Bool × Option Bool ×
  Option String × Option Int × Option Int × Option Int × Option String × Option Int × Option String

def treasuryAssumptions (xs : List TreasuryAssumption) : List TreasuryOut :=
  let notDeleted := filter3 (fun t => eq3 t.isDeleted (some false)) xs
  let latest := rowNumberTop firstPick maxS (fun t => [kS t.productId]) (·.effectiveDate) notDeleted
  let rec1 := explode (·.recurringSettings) latest
  let rec2 := rec1.flatMap (fun (t, r) => ((t.costTiers).getD []).map (fun c => (t, r, c)))
  let k := fun (x : Option Float) => x.map sparkDoubleKey
  distinct (rec2.map (fun (t, r, c) =>
    (t.productId, t.productName, t.serviceCode, t.productFamilyGuid, t.effectiveDate, t.isDeleted, t.isEnabled,
     r.id, k r.upperRangeLimit, k r.defaultUnitPrice, k r.perUnitCost, c.id, k c.perUnitCost, t.productAssumptionSetId)))

end D2P

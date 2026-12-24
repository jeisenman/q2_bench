import Lean.Data.Json
import DeliveryToPromise

/-!
`d2p-check`: run the Lean model on the synthetic suite.

Reads the fixtures and the 50-column oracle exactly as committed:
`src/workspaces/data_engineering/investigations/formal_lineage_2026_10_29/synthetic/cases.json`
and `golden-report.json`. Each case is built the way the Databricks harness
(`synthetic/stages.py`, `stages_upstream.py`, `jobs.py`, `runner.py`) builds
it, the corresponding Lean function is evaluated, and every expected key is
compared with `runner.py`'s rule: numbers by value, `null` for absent values.
-/
open Lean D2P

def jget (j : Json) (k : String) : Json := (j.getObjVal? k).toOption.getD Json.null
def jstr (j : Json) : Option String := j.getStr?.toOption
def jnum (j : Json) : Option Float := (j.getNum?.toOption).map JsonNumber.toFloat
def jint (j : Json) : Option Int := (j.getNum?.toOption).map (fun n => n.mantissa / (10 : Int) ^ n.exponent)
def jbool (j : Json) : Option Bool := j.getBool?.toOption
def jarr (j : Json) : Option (List Json) := (j.getArr?.toOption).map Array.toList

def jS : Option String → Json | some s => .str s | none => .null
def jF : Option Float → Json | some f => toJson f | none => .null
def jI : Option Int → Json | some i => .num (JsonNumber.fromInt i) | none => .null
def jN (n : Nat) : Json := .num (JsonNumber.fromNat n)
def jMarkers (xs : List (Option String)) : Json :=
  .arr ((xs.filterMap id).mergeSort (· ≤ ·) |>.map Json.str).toArray

def TODAY : Date := ⟨daysFromCivil 2026 10 29⟩
def RUN : Stamp := ⟨TODAY, 5 * 3600⟩

def errJson (e : String) : Json := Json.mkObj [("outcome", "error"), ("error_type", .str e)]

/-! ## Fixture decoding -/

def accountFromJson (j : Json) : AccountRow String :=
  { marker := jstr (jget j "Marker"),
    opportunityOtherIncome := jnum (jget j "OpportunityOtherIncome"),
    opportunityDepositAverageBalance := jnum (jget j "OpportunityDepositAverageBalance"),
    opportunityStageStatus := jstr (jget j "OpportunityStageStatus"),
    opportunityIsDeleted := jbool (jget j "OpportunityIsDeleted"),
    scenarioType := jstr (jget j "ScenarioType"),
    relationshipId := jstr (jget j "RelationshipId"),
    closeDate := jstr (jget j "CloseDate") }

structure KRow where
  key : Option String
  marker : Option String
  version : Option String
  value : Option Int

def kRow (j : Json) : KRow :=
  ⟨jstr (jget j "Key"), jstr (jget j "Marker"), jstr (jget j "VersionPartition"), jint (jget j "Value")⟩

/-! ## Full-job inputs (`synthetic/jobs.py:_full_inputs`) -/

def fullInputs (mode : String) : Inputs :=
  let acct : AccountRow String :=
    { opportunityId := "SYN_OPP", opportunityName := "SYN_OPPORTUNITY", ownerName := "SYN_OWNER",
      ownerId := "SYN_OWNER", createdDate := "2026-08-01", pricingDate := "2026-08-01",
      closeDate := some "2026-09-01", lastModified := "2026-10-02 13:00:00",
      relationshipId := "SYN_REL", scenarioType := "Pipeline",
      opportunityRoe := some 1.0, opportunityTargetRoe := some 1.0, opportunityAverageEquity := some 1.0,
      opportunityDepositAverageBalance := some 100.0, opportunityLoanCommitment := some 1000.0,
      opportunityOtherIncome := some 0.0,
      opportunityStageStatus := if mode == "opps_zero" then "InOrigination" else "ClosedWon",
      opportunityLoanOnlyRoe := some 1.0, opportunityLoanOnlyTargetRoe := some 1.0,
      opportunityLoanOnlyAverageEquity := some 1.0,
      relationshipStrategicRoeIfWeWin := some 1.0, relationshipFtpRoeIfWeWin := some 1.0,
      relationshipStrategicAverageEquityIfWeWin := some 1.0, relationshipFtpAverageEquityIfWeWin := some 1.0,
      opportunityIsDeleted := some false, ownerEmail := "owner@example.invalid",
      depositAmount := some 100.0, cdOriginationDate := "2026-01-01",
      depositProductType := "ZeroInterestDemand", cdTerm := some 12, accountType := "Deposit" }
  let users : List User := if mode == "empty_users" then [] else
    [{ userId := if mode == "owner_missing" then "UNMATCHED" else "SYN_OWNER",
       userHomeRegionId := "SYN_REGION", datePartition := some 20261001 }]
  let regions : List Region := if mode == "empty_regions" then [] else
    [{ regionId := "SYN_REGION", regionName := "SYN_OWNER_REGION", datePartition := some 20261001 }]
  let bal : Balances :=
    { relationshipGuid := if mode == "missing_core_match" then "UNMATCHED" else "SYN_REL",
      zeroInterestDepositBalance := some (if mode == "core_zero" then 0.0 else 100.0),
      interestBearingDepositBalance := some 0.0, timedDepositBalance := some 0.0,
      datePartition := some (if mode == "stale" then 20260930 else 20261001),
      treasuryInterestBearingBalance := some 0.0, treasuryHybridBalance := some 0.0 }
  let rel : Relationship :=
    { relationshipId := if mode == "missing_relationship" then "UNMATCHED" else "SYN_REL",
      relationshipName := "SYN_RELATIONSHIP", ownerName := "SYN_REL_OWNER", strategicRoe := some 0.12,
      regionName := "SYN_REL_REGION", ftpRoe := some 0.08, datePartition := some 20261001,
      ownerEmail := "relationship@example.invalid" }
  { accountLevel := if mode == "missing" then none else some [acct],
    aggregateBalances := some [bal], relationships := some [rel],
    regions := some regions, users := some users }

/-! ## Case evaluation -/

def windowCase (months : Int) (days : Int) (weight : Int) : Json :=
  let close : Date := ⟨daysFromCivil 2023 10 30⟩
  let row : StatRow :=
    { opportunityId := "SYN_OPP", depositType := "ZeroInterestDemand",
      closeDate := some close, datePartitionDate := some (close.addDays days),
      balance := some 100.0, daysInEffect := some weight }
  let base : Out := default
  let o : Out := { base with row := { base.row with tl := { base.row.tl with
    depositType := "ZeroInterestDemand", opp := { base.row.tl.opp with opportunityId := "SYN_OPP" } } } }
  let window := deliveryWindow 36 [row]
  let start := (leftJoin outKey (fun s => [kS s.opportunityId, kS s.depositType]) [o] (deliveryStart window)).map
    (fun (o, s) => { o with start := s })
  match windowStatistics months window start with
  | r :: _ =>
    let w := if months == 6 then r.w6 else if months == 12 then r.w12 else if months == 24 then r.w24 else r.w36
    Json.mkObj [("average", jF w.avg), ("start", jF (r.start.bind (·.startingBalance)))]
  | [] => errJson "no rows"

def treasuryCase (patch : Json) : Json :=
  let recurring : Recurring := ⟨"P", some 100.0, some 1.0, some 1.0⟩
  let tier : CostTier := ⟨"C", some 1.0⟩
  let base : TreasuryAssumption :=
    { productId := "SYN_PRODUCT", productName := "Synthetic", serviceCode := "SYN", productFamilyGuid := "F",
      effectiveDate := "2026-10-01", isDeleted := some false, isEnabled := some true,
      productAssumptionSetId := "A", recurringSettings := some [recurring], costTiers := some [tier] }
  let has := fun k => (patch.getObjVal? k).toOption.isSome
  let t1 := if has "IsDeleted" then { base with isDeleted := jbool (jget patch "IsDeleted") } else base
  -- the fixtures only patch arrays to [] or null
  let t2 := if has "RecurringSettings" then
      { t1 with recurringSettings := (jarr (jget patch "RecurringSettings")).map (fun _ => []) } else t1
  let t3 := if has "CostTiers" then
      { t2 with costTiers := (jarr (jget patch "CostTiers")).map (fun _ => []) } else t2
  Json.mkObj [("count", jN (treasuryAssumptions [t3]).length)]

def fullJobCase (mode : String) : Json :=
  match runD2P {} TODAY (fullInputs mode) with
  | .error (.exit _) => Json.mkObj [("outcome", "exit")]
  | .error (.error e) => errJson e
  | .ok rows =>
    let first := rows.head?
    Json.mkObj [("outcome", "rows"), ("count", jN rows.length),
      ("deposit", jF (first.map (·.row.tl.oppDepositsPromised))),
      ("core", jF (first.bind (·.row.core.bind (·.lastCoreBalancePerDepositType)))),
      ("average6", jF (first.bind (·.w6.avg))),
      ("owner_region", jS (first.bind (·.row.owner.bind (·.opportunityOwnerRegion))))]

def cellJson : Cell → Json
  | .null => .null
  | .str s => .str s
  | .num f => toJson f
  | .int i => .num (JsonNumber.fromInt i)
  | .date d => .str d.iso
  | .bool b => .bool b

def reportCase (d : Json) : Json :=
  let dtype := match jstr (jget d "dtype") with
    | some "Int64" => RaDtype.int64
    | some "float64" => RaDtype.float64
    | _ => RaDtype.object
  let v := jget d "value"
  let ra : Cell := match dtype with
    | .int64 => match jint v with | some i => .int i | none => .null
    | .float64 => match jnum v with | some f => .num f | none => .null
    | .object => match jstr v with | some s => .str s | none => .null
  let row : PRow := FINAL_COLS.map (fun (old, _) =>
    if old == "OpportunityId" then (old, .str "SYN_OPP")
    else if old == "OpportunityLastModified" then (old, .str "2026-10-02 13:00:00")
    else if old == "LastRaRunDate" then (old, ra)
    else (old, .num 1.0))
  let rows := if jbool (jget d "empty") == some true then [] else [row]
  let input := if jbool (jget d "missing") == some true then none else some rows
  match runReport dtype input with
  | .error (.exit _) => Json.mkObj [("outcome", "exit")]
  | .error (.error e) => errJson e
  | .ok out =>
    Json.mkObj [("outcome", "rows"), ("count", jN out.length),
      ("columns", jN ((out.head?.map List.length).getD 0)),
      ("date", ((out.head?.bind (·.get? "Last RA Run Date")).map cellJson).getD .null)]

def dispatchCase (d : Json) : Json :=
  let age := (jget d "age_hours").getNum?.toOption.getD 0
  let micros := age.mantissa * 3600 * 1000000 / (10 : Int) ^ age.exponent
  let env : DispatchEnv :=
    { ageMicros := micros, backfill := (jbool (jget d "backfill")).getD false,
      outputResource := !((jbool (jget d "no_resource")).getD false),
      sourceFiles := ((jint (jget d "file_count")).getD 1).toNat }
  let (o, writes) := dispatch env
  let outcome := match o with | .written => "written" | .exit => "exit" | .error => "error"
  Json.mkObj [("outcome", .str outcome), ("writes", jN writes.length)]

def eval (stage : String) (d : Json) (control : Json) (expected : Json) : Json :=
  match stage with
  | "opportunity" =>
    let rows := [accountFromJson control, accountFromJson (jget d "row")]
    Json.mkObj [("markers", jMarkers ((filterAccountLevel TODAY 1096 rows).map (·.marker)))]
  | "versions" =>
    let rows := ((jarr (jget d "rows")).getD []).map kRow
    let minor := (jint (jget d "minor")).map Int.toNat
    let f := if jstr (jget d "backend") == some "spark" then sparkLatestMinor else pandasLatestMinor
    match f (·.version) [fun r => kS r.key] (some 1) minor rows with
    | .ok out => Json.mkObj [("markers", jMarkers (out.map (·.marker)))]
    | .error e => errJson e
  | "asof" =>
    let col := (jstr (jget d "column")).getD ""
    let spark := jstr (jget d "backend") == some "spark"
    let vals := (jarr (jget d "values")).getD []
    let cellOf (v : Json) : Cell :=
      match v with
      | .null => .null
      | .str s => .str s
      | other => match jint other with
        | some i => if spark then .int i else .str (toString i)  -- pandas: Int64 → string dtype
        | none => .null
    let rows := (["before", "equal", "after", "null"].zip vals).map (fun (m, v) => (m, cellOf v))
    let f := if spark then sparkAsOf (α := String × Cell) else pandasAsOf
    match f col (·.2) RUN rows with
    | .ok out => Json.mkObj [("markers", jMarkers (out.map (some ·.1)))]
    | .error e => errJson e
  | "ranking" =>
    let rows := ((jarr (jget d "rows")).getD []).map kRow
    let part := fun (r : KRow) => [kS r.key]
    if jstr (jget d "rank") == some "rank" then
      Json.mkObj [("markers", jMarkers ((rankTop maxI part (·.value) rows).map (·.marker)))]
    else
      let out := rowNumberTop firstPick maxI part (·.value) rows
      let ambiguous := (topGroups maxI part (·.value) rows).any (fun g => g.length > 1)
      if (jget expected "ambiguous") != .null then
        Json.mkObj [("count", jN out.length), ("ambiguous", .bool ambiguous)]
      else Json.mkObj [("markers", jMarkers (out.map (·.marker)))]
  | "account_extract" =>
    let row : AccountRow Date :=
      { opportunityId := "SYN_OPP", pricingDate := "2026-10-01",
        depositAmount := some 100.0, cdOriginationDate := "2026-01-01", depositProductType := "TimedDeposit",
        cdTerm := some 12, accountType := jstr (jget d "account_type") }
    Json.mkObj [("count", jN (depositExtraction [row]).length)]
  | "promised" =>
    let base : Opp := default
    let opp : Opp := { base with opportunityId := "SYN_OPP" }
    let dep : Deposit :=
      { opportunityId := "SYN_OPP", pricingDate := jstr (jget d "pricing"),
        depositAmount := jnum (jget d "balance"), cdOriginationDate := none,
        depositType := jstr (jget d "type"), cdTerm := none,
        maturityDate := (jstr (jget d "maturity")).bind sparkToDate }
    match addDepositsPromisedByType [opp] [dep] with
    | [t] => Json.mkObj [("deposit_type", jS t.depositType), ("promised", toJson t.oppDepositsPromised)]
    | _ => errJson "expected one row"
  | "core_positive" =>
    let b : Balances :=
      { relationshipGuid := "SYN_REL", datePartition := some 20261001,
        zeroInterestDepositBalance := jnum (jget d "balance"), interestBearingDepositBalance := some 0.0,
        timedDepositBalance := some 0.0, treasuryInterestBearingBalance := some 0.0, treasuryHybridBalance := some 0.0 }
    Json.mkObj [("count", jN (coreReshaping [b]).length)]
  | "timeseries" =>
    let dp := (TODAY.addDays (-((jint (jget d "offset")).getD 0))).yyyymmdd
    let c : CoreLong := ⟨some dp, "SYN_REL", "ZeroInterestDemand", some 100.0⟩
    Json.mkObj [("count", jN (timeSeriesWeighting TODAY 1096 [c]).length)]
  | "window" =>
    windowCase ((jint (jget d "months")).getD 0) ((jint (jget d "days")).getD 0) ((jint (jget d "weight")).getD 1)
  | "writer" =>
    let ansi := (jbool (jget d "ansi")).getD false
    let value := if (jbool (jget d "missing")).getD false then none else some (jstr (jget d "value"))
    match writerSelectCast ansi value with
    | .ok v => Json.mkObj [("outcome", "rows"), ("value", jI v)]
    | .error e => errJson e
  | "ra_distinct" =>
    let rows := ((jarr (jget d "rows")).getD []).map (fun r =>
      (RaRow.mk (jstr (jget r "Key")) (jint (jget r "DatePartition")) (jint (jget r "Score"))))
    match validateDistinctness (fun (r : RaRow) => [kS r.key]) rows with
    | .ok out => Json.mkObj [("outcome", "rows"), ("count", jN out.length)]
    | .error e => errJson e
  | "hq_rerun" =>
    let primary := [20261001, 20261002].map (fun dp => RunRow.mk (some dp) "r" none)
    let sink : List SinkRow := [⟨some 20261001, "v1.0", "2026-10-29"⟩]
    let out := setPartitions primary (some ([⟨some 20261001, none, "v1.0"⟩], sink)) "2026-10-29" none
      [20261001, 20261002] [20261001]
    Json.mkObj [("dates", .arr ((out.filterMap (·.datePartition)).mergeSort (· ≤ ·) |>.map (fun i => jI (some i))).toArray)]
  | "hq_delta" =>
    let rows := fun (k : String) => ((jarr (jget d k)).getD []).map (fun v => RunRow.mk (some 20261001) (jstr v) "v1.0")
    let (a, r) := identifyNewRunPartitions (rows "primary") (rows "sink")
    Json.mkObj [("active", jN a.length), ("replaced", jN r.length)]
  | "hq_cap" =>
    let primary := [20261001, 20261002].map (fun dp => RunRow.mk (some dp) "r" none)
    let out := setPartitions primary none "2026-10-29" ((jint (jget d "cap")).map Int.toNat) [20261001, 20261002] []
    Json.mkObj [("count", jN out.length)]
  | "ra_dedup" =>
    let rows := ((jarr (jget d "scores")).getD []).map (fun s => RaRow.mk "k" (jint (jget d "date")) (jint s))
    Json.mkObj [("count", jN (deterministicDedup rows).length)]
  | "snapshot_latest" =>
    let rows := ((jarr (jget d "rows")).getD []).map (fun r =>
      SnapRow.mk (jstr (jget r "OpportunityId")) (jint (jget r "DatePartition")) (jstr (jget r "AccountId")) (jstr (jget r "Marker")))
    Json.mkObj [("markers", jMarkers ((snapshotLatest rows).map (·.marker)))]
  | "snapshot_replace" =>
    let rows := fun k => ((jarr (jget d k)).getD []).map (fun r =>
      SnapRow.mk (jstr (jget r "OpportunityId")) none (jstr (jget r "AccountId")) none)
    Json.mkObj [("accounts", jMarkers ((resolveChangeData (rows "prior") (rows "changes")).map (·.accountId)))]
  | "optional_branch" =>
    let present := (jbool (jget d "present")).getD false
    Json.mkObj [("branch_enabled", .bool (optionalBranch (if present then some () else none))),
                ("evidence_tier", "source_predicate_only")]
  | "core_latest" | "core_aggregate" =>
    let row := fun dp b => (CoreLong.mk (some dp) "SYN_REL" "ZeroInterestDemand" (some b))
    let rows := if stage == "core_latest" then [row 20261001 100.0, row 20261002 0.0]
      else List.replicate ((jint (jget d "count")).getD 0).toNat (row 20261001 100.0)
    let out := coreSummary (coreLatest (filter3 (fun c => gtZero c.balance) rows))
    if stage == "core_latest" then
      Json.mkObj [("date", jI (out.head?.bind (·.lastRaRunDate))),
                  ("balance", jF (out.head?.bind (·.lastCoreBalancePerDepositType)))]
    else Json.mkObj [("rows", jN out.length), ("balance", jF (out.head?.bind (·.lastCoreBalancePerDepositType)))]
  | "history_scenario" =>
    let arr := (jarr (jget d "array")).map (·.map (fun s => Scenario.mk (jbool (jget s "isPipelineScenario")) (jstr (jget s "scenarioType"))))
    Json.mkObj [("count", jN (scenarioLevel [arr]).length)]
  | "history_account" =>
    Json.mkObj [("count", jN (accountLevel [jarr (jget d "array")]).length)]
  | "history_empty" =>
    Json.mkObj [("count", jN (scenariosWithNoAccounts [jarr (jget d "array")]).length)]
  | "treasury" => treasuryCase (jget d "patch")
  | "full_job" => fullJobCase ((jstr (jget d "mode")).getD "")
  | "report" => reportCase d
  | "dispatch" => dispatchCase d
  | other => errJson ("no Lean evaluator for stage " ++ other)

/-! ## Comparison (`synthetic/runner.py`) -/

partial def canonEq : Json → Json → Bool
  | .null, .null => true
  | .bool a, .bool b => a == b
  | .str a, .str b => a == b
  | .num a, .num b => a.toFloat == b.toFloat
  | .arr a, .arr b => a.size == b.size && (a.toList.zip b.toList).all (fun (x, y) => canonEq x y)
  | _, _ => false

def objKeys (j : Json) : List String :=
  match j with
  | .obj kvs => kvs.fold (fun acc k _ => acc ++ [k]) []
  | _ => []

/-- Key order of the first object in golden-report.json, read from its text
(Lean's `Json` object is a sorted map and does not keep order). -/
def goldenKeyOrder (text : String) : List String :=
  (text.splitOn "\n").filterMap (fun line =>
    let t := line.trim
    if t.startsWith "\"" then (t.splitOn "\"")[1]? else none)

def main (args : List String) : IO UInt32 := do
  let root := args.headD "../../src/workspaces/data_engineering/investigations/formal_lineage_2026_10_29/synthetic"
  let outPath := args[1]?.getD "results/lean-results.json"
  let fixture ← IO.ofExcept (Json.parse (← IO.FS.readFile (root ++ "/cases.json")))
  let goldenText ← IO.FS.readFile (root ++ "/golden-report.json")
  let golden ← IO.ofExcept (Json.parse goldenText)
  let control := jget fixture "control_row"
  let cases := (jarr (jget fixture "cases")).getD []
  let mut results : Array Json := #[]
  let mut failures : Array String := #[]
  for c in cases do
    let id := (jstr (jget c "id")).getD "?"
    let stage := (jstr (jget c "stage")).getD "?"
    let expected := jget c "expected"
    let actual := eval stage (jget c "data") control expected
    let mismatched := (objKeys expected).filter (fun k => !canonEq (jget actual k) (jget expected k))
    let status := if mismatched.isEmpty then "pass" else "fail"
    if !mismatched.isEmpty then
      failures := failures.push (s!"{id} [{stage}]: " ++ ", ".intercalate (mismatched.map (fun k =>
        s!"{k} expected {(jget expected k).compress} got {(jget actual k).compress}")))
    results := results.push (Json.mkObj [("id", .str id), ("stage", .str stage), ("status", .str status),
      ("expected", expected), ("observed", actual), ("mismatched_keys", .arr (mismatched.map Json.str).toArray)])
  -- golden_report_all_50_columns (runner.py:_golden_report)
  let goldenRows := (jarr golden).getD []
  let goldenResult : Json × List String :=
    match reportingPath {} TODAY (fullInputs "golden") with
    | .error e => (errJson (reprStr e), ["reporting path stopped: " ++ reprStr e])
    | .ok rows =>
      let actual := rows.map (fun r => Json.mkObj (r.map (fun (k, v) => (k, cellJson v))))
      let orderOk := (rows.head?.map (·.map Prod.fst)) == some (goldenKeyOrder goldenText)
      let countOk := rows.length == goldenRows.length
      let cellDiffs := (rows.zip goldenRows).flatMap (fun (r, g) =>
        (objKeys g).filterMap (fun k =>
          let a := ((r.find? (·.1 == k)).map (fun kv => cellJson kv.2)).getD (.str "<absent>")
          if canonEq a (jget g k) then none else some s!"{k}: expected {(jget g k).compress} got {a.compress}"))
      let problems := (if orderOk then [] else ["report column order differs"]) ++
        (if countOk then [] else [s!"row count expected {goldenRows.length} got {rows.length}"]) ++ cellDiffs
      (Json.mkObj [("rows", .arr actual.toArray), ("column_count", jN ((rows.head?.map List.length).getD 0))], problems)
  let (gObs, gProblems) := goldenResult
  results := results.push (Json.mkObj [("id", "golden_report_all_50_columns"), ("stage", "integration"),
    ("status", .str (if gProblems.isEmpty then "pass" else "fail")), ("observed", gObs),
    ("mismatches", .arr (gProblems.map Json.str).toArray)])
  for p in gProblems do failures := failures.push ("golden_report_all_50_columns: " ++ p)
  let passed := (results.filter (fun r => jget r "status" == .str "pass")).size
  let summary := Json.mkObj [("format", "q2-d2p-lean-result/v1"), ("synthetic", .bool true),
    ("lean", .str Lean.versionString), ("model", "formal-lineage/delivery-to-promise"),
    ("source_pin", "di-pipelines fd9d9b74b53946150a01ed68fb87e4ffa4b7bc1e"),
    ("passed", jN passed), ("failed", jN (results.size - passed)), ("cases", .arr results)]
  IO.FS.createDirAll ((System.FilePath.mk outPath).parent.getD ".")
  IO.FS.writeFile outPath (summary.pretty ++ "\n")
  IO.println s!"Lean model: {passed}/{results.size} checks pass ({cases.length} scenarios + golden 50-column row)"
  for f in failures do IO.println ("MISMATCH " ++ f)
  return if failures.isEmpty then 0 else 1

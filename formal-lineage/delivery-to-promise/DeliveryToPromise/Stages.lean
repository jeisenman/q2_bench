import DeliveryToPromise.Sql
import DeliveryToPromise.Date

/-
Stage functions of DeliveryToPromiseData v1.3.

Source: di-pipelines fd9d9b74b53946150a01ed68fb87e4ffa4b7bc1e,
`ds-jobs/src/datascience_jobs/jobs/data/delivery_to_promise/delivery_to_promise_data.py`
(sha256 e2fc7477f6207feef81c49cac00c1977022d6af1be71f2c696f0e0b5d81976b0),
cited below as `data.py:LINE`. Helpers come from
`ds-jobs/src/datascience_jobs/utils/datascience_helpers.py` (`helpers.py:LINE`).

Each stage keeps the source's step order so that the step-by-step program can
be compared with the single-pass specifications in `Spec.lean`.
-/
namespace D2P

/-! ## Row types -/

/-- One AccountLevelOpportunitiesSnapshot row. `CD` is the CloseDate type:
`String` as read, `Date` after `filter_account_level` re-types it. `marker`
is a fixture-only column carried through unchanged. -/
structure AccountRow (CD : Type) where
  marker : Option String := none
  opportunityId : Option String := none
  opportunityName : Option String := none
  ownerName : Option String := none
  ownerId : Option String := none
  createdDate : Option String := none
  pricingDate : Option String := none
  closeDate : Option CD := none
  lastModified : Option String := none
  relationshipId : Option String := none
  scenarioType : Option String := none
  opportunityRoe : Option Float := none
  opportunityTargetRoe : Option Float := none
  opportunityAverageEquity : Option Float := none
  opportunityDepositAverageBalance : Option Float := none
  opportunityLoanCommitment : Option Float := none
  opportunityOtherIncome : Option Float := none
  opportunityStageStatus : Option String := none
  opportunityLoanOnlyRoe : Option Float := none
  opportunityLoanOnlyTargetRoe : Option Float := none
  opportunityLoanOnlyAverageEquity : Option Float := none
  relationshipStrategicRoeIfWeWin : Option Float := none
  relationshipFtpRoeIfWeWin : Option Float := none
  relationshipStrategicAverageEquityIfWeWin : Option Float := none
  relationshipFtpAverageEquityIfWeWin : Option Float := none
  opportunityIsDeleted : Option Bool := none
  ownerEmail : Option String := none
  depositAmount : Option Float := none
  cdOriginationDate : Option String := none
  depositProductType : Option String := none
  cdTerm : Option Int := none
  accountType : Option String := none
  deriving Repr, Inhabited

/-- OPPORTUNITY_COLUMNS after select/rename (`data.py:43-70`). -/
structure Opp where
  marker : Option String
  opportunityId : Option String
  opportunityName : Option String
  opportunityOwner : Option String
  ownerId : Option String
  createdDate : Option String
  pricingDate : Option String
  opportunityCloseDate : Option Date
  opportunityLastModified : Option String
  relationshipGuid : Option String
  scenarioType : Option String
  opportunityRoe : Option Float
  opportunityTargetRoe : Option Float
  opportunityAverageEquity : Option Float
  oppDepositsPromisedAllTypes : Option Float
  oppLoanCommitment : Option Float
  oppOtherIncomePromised : Option Float
  opportunityStageStatus : Option String
  opportunityLoanOnlyRoe : Option Float
  opportunityLoanOnlyTargetRoe : Option Float
  opportunityLoanOnlyAverageEquity : Option Float
  relationshipStrategicRoeIfWeWin : Option Float
  relationshipFtpRoeIfWeWin : Option Float
  relationshipStrategicAverageEquityIfWeWin : Option Float
  relationshipFtpAverageEquityIfWeWin : Option Float
  opportunityIsDeleted : Option Bool
  opportunityOwnerEmail : Option String
  deriving Repr, Inhabited

/-- ACCOUNT_COLUMNS plus MaturityDate (`data.py:72-79`, `:157`). -/
structure Deposit where
  opportunityId : Option String
  pricingDate : Option String
  depositAmount : Option Float
  cdOriginationDate : Option String
  depositType : Option String
  cdTerm : Option Int
  maturityDate : Option Date
  deriving Repr, Inhabited

/-- Opportunity × deposit type after `add_deposits_promised_by_type`. -/
structure TypeLevel where
  opp : Opp
  depositType : Option String
  oppDepositsPromised : Float
  deriving Repr, Inhabited

/-- REL_AGG_BALANCES_COLS (`data.py:81-91`); average balances are unused downstream. -/
structure Balances where
  relationshipGuid : Option String := none
  zeroInterestDepositBalance : Option Float := none
  interestBearingDepositBalance : Option Float := none
  timedDepositBalance : Option Float := none
  datePartition : Option Int := none
  treasuryInterestBearingBalance : Option Float := none
  treasuryHybridBalance : Option Float := none
  deriving Repr, Inhabited

/-- Long core balance row; `stack` emits literal, never-null type names. -/
structure CoreLong where
  datePartition : Option Int
  relationshipGuid : Option String
  depositType : String
  balance : Option Float
  deriving Repr, Inhabited

/-- `add_summary_columns_to_core_deposits` output (`data.py:189-202`). -/
structure CoreFinal where
  relationshipGuid : Option String
  lastRaRunDate : Option Int
  lastCoreBalanceAllDeposits : Option Float
  depositType : Option String
  lastCoreBalancePerDepositType : Option Float
  deriving Repr, Inhabited

/-- `make_core_deposit_time_series` output (`data.py:162-186`). -/
structure TimeSeries where
  relationshipGuid : Option String
  depositType : String
  datePartition : Option Int
  coreBalancePerDepositProductType : Option Float
  datePartitionDate : Option Date
  daysAgo : Option Int
  daysInEffect : Option Int
  deriving Repr, Inhabited

structure User where
  userId : Option String := none
  userHomeRegionId : Option String := none
  datePartition : Option Int := none
  deriving Repr, Inhabited

structure Region where
  regionId : Option String := none
  regionName : Option String := none
  datePartition : Option Int := none
  deriving Repr, Inhabited

/-- USER_COLS ⋈ REGION_COLS (`data.py:37-41`, `:353`). -/
structure OwnerRegion where
  ownerId : Option String
  opportunityOwnerRegion : Option String
  deriving Repr, Inhabited

/-- Relationships Derived row; RELATIONSHIPS_COLS renames (`data.py:93-102`). -/
structure Relationship where
  relationshipId : Option String := none
  relationshipName : Option String := none
  ownerName : Option String := none
  strategicRoe : Option Float := none
  regionName : Option String := none
  ftpRoe : Option Float := none
  datePartition : Option Int := none
  ownerEmail : Option String := none
  deriving Repr, Inhabited

/-- Opportunity-type row after the three enrichment left joins (`data.py:419-421`). -/
structure D2PRow where
  tl : TypeLevel
  owner : Option OwnerRegion
  ra : Option Relationship
  core : Option CoreFinal
  deriving Repr, Inhabited

/-- Columns of `forstats` that the window statistics read (`data.py:422`, `:247-250`). -/
structure StatRow where
  opportunityId : Option String
  depositType : Option String
  closeDate : Option Date
  datePartitionDate : Option Date
  balance : Option Float
  daysInEffect : Option Int
  deriving Repr, Inhabited

structure StartStat where
  opportunityId : Option String
  depositType : Option String
  deliveryWindowStart : Option Date
  startingBalance : Option Float
  deriving Repr, Inhabited

structure WindowStat where
  avg : Option Float := none
  max : Option Float := none
  ending : Option Float := none
  windowEnd : Option Date := none
  deriving Repr, Inhabited

/-- Final DeliveryToPromiseData row (before uploader casting). -/
structure Out where
  row : D2PRow
  start : Option StartStat
  w6 : WindowStat := {}
  w12 : WindowStat := {}
  w24 : WindowStat := {}
  w36 : WindowStat := {}
  deriving Repr, Inhabited

/-! ## Ordering keys -/

/-- Spark's total order on doubles as an `Int`: -0.0 = 0.0, NaN greatest. -/
def sparkDoubleKey (x : Float) : Int :=
  if x.isNaN then (2 : Int) ^ 64
  else if x == 0.0 then 0
  else
    let b := x.toBits.toNat
    if b ≥ 2 ^ 63 then -((b - 2 ^ 63 : Nat) : Int) else (b : Int)

/-! ## Opportunity filter and history window (`data.py:115-141`) -/

/-- Opportunity filter (`data.py:129-134`): five steps, run in source order. -/
def opportunityFilter {CD} (xs : List (AccountRow CD)) : List (AccountRow CD) :=
  let s1 := filter3 (fun r => or3 (gtZero r.opportunityOtherIncome) (gtZero r.opportunityDepositAverageBalance)) xs
  let s2 := filter3 (fun r => eq3 r.opportunityStageStatus (some "ClosedWon")) s1
  let s3 := filter3 (fun r => not3 r.opportunityIsDeleted) s2
  let s4 := filter3 (fun r => eq3 r.scenarioType (some "Pipeline")) s3
  -- dropna(how='all', subset=['RelationshipId']) keeps non-null, including ""
  filter3 (fun r => some r.relationshipId.isSome) s4

/-- CloseDate re-typing (`data.py:137`): `to_date(cast(CloseDate as string))`. -/
def retypeCloseDate (r : AccountRow String) : AccountRow Date :=
  { r with closeDate := r.closeDate.bind sparkToDate }

def daysSinceClose (today : Date) (r : AccountRow Date) : Option Int :=
  datediff (some today) r.closeDate

/-- History window (`data.py:136-140`): 0 ≤ DaysSinceClose < lookback. -/
def historyWindow (today : Date) (lookback : Int) (xs : List (AccountRow Date)) : List (AccountRow Date) :=
  filter3 (fun r => and3 (lt3 (daysSinceClose today r) (some lookback)) (le3 (some 0) (daysSinceClose today r))) xs

/-- `filter_account_level` (`data.py:115-141`). -/
def filterAccountLevel (today : Date) (lookback : Int) (xs : List (AccountRow String)) : List (AccountRow Date) :=
  historyWindow today lookback ((opportunityFilter xs).map retypeCloseDate)

/-! ## Representative opportunity row (`data.py:389-390`, `helpers.py:588-618`) -/

def selectOpp (r : AccountRow Date) : Opp :=
  { marker := r.marker, opportunityId := r.opportunityId, opportunityName := r.opportunityName,
    opportunityOwner := r.ownerName, ownerId := r.ownerId, createdDate := r.createdDate,
    pricingDate := r.pricingDate, opportunityCloseDate := r.closeDate,
    opportunityLastModified := r.lastModified, relationshipGuid := r.relationshipId,
    scenarioType := r.scenarioType, opportunityRoe := r.opportunityRoe,
    opportunityTargetRoe := r.opportunityTargetRoe,
    opportunityAverageEquity := r.opportunityAverageEquity,
    oppDepositsPromisedAllTypes := r.opportunityDepositAverageBalance,
    oppLoanCommitment := r.opportunityLoanCommitment,
    oppOtherIncomePromised := r.opportunityOtherIncome,
    opportunityStageStatus := r.opportunityStageStatus,
    opportunityLoanOnlyRoe := r.opportunityLoanOnlyRoe,
    opportunityLoanOnlyTargetRoe := r.opportunityLoanOnlyTargetRoe,
    opportunityLoanOnlyAverageEquity := r.opportunityLoanOnlyAverageEquity,
    relationshipStrategicRoeIfWeWin := r.relationshipStrategicRoeIfWeWin,
    relationshipFtpRoeIfWeWin := r.relationshipFtpRoeIfWeWin,
    relationshipStrategicAverageEquityIfWeWin := r.relationshipStrategicAverageEquityIfWeWin,
    relationshipFtpAverageEquityIfWeWin := r.relationshipFtpAverageEquityIfWeWin,
    opportunityIsDeleted := r.opportunityIsDeleted, opportunityOwnerEmail := r.ownerEmail }

def oppKey (o : Opp) : Key := [kS o.opportunityId]

/-- row_number by OppDepositsPromisedAllTypes DESC per OpportunityId. -/
def representative (pick : List Opp → Option Opp) (xs : List Opp) : List Opp :=
  rowNumberTop pick maxI oppKey (fun o => o.oppDepositsPromisedAllTypes.map sparkDoubleKey) xs

/-! ## Deposit extraction (`data.py:144-159`) -/

def toDeposit (r : AccountRow Date) : Deposit :=
  { opportunityId := r.opportunityId, pricingDate := r.pricingDate,
    depositAmount := r.depositAmount, cdOriginationDate := r.cdOriginationDate,
    depositType := r.depositProductType, cdTerm := r.cdTerm,
    maturityDate := addMonths (r.cdOriginationDate.bind sparkToDate) r.cdTerm }

def depositExtraction (xs : List (AccountRow Date)) : List Deposit :=
  (filter3 (fun r => eq3 r.accountType (some "Deposit")) xs).map toDeposit

/-! ## Timed deposits and treasury normalization (`data.py:205-238`) -/

/-- Retain non-timed deposits or those maturing on/after PricingDate (`data.py:231`).
The string PricingDate is cast to a date for the comparison. -/
def timedPredicate (d : Deposit) : Bool3 :=
  or3 (ne3 d.depositType (some "TimedDeposit")) (le3 (d.pricingDate.bind sparkToDate) d.maturityDate)

def timedDeposits (xs : List Deposit) : List Deposit := filter3 timedPredicate xs

/-- TREASURY_DEPOSIT_TYPE_MAPPINGS (`data.py:109-112`), coalesce(map[t], t) (`:220`). -/
def normalizeType : Option String → Option String
  | some "TreasuryZeroInterestDemand" => some "ZeroInterestDemand"
  | some "TreasuryInterestBearingDemand" => some "InterestBearingDemand"
  | t => t

def treasuryNormalization (xs : List Deposit) : List Deposit :=
  xs.map (fun d => { d with depositType := normalizeType d.depositType })

structure Promised where
  opportunityId : Option String
  depositType : Option String
  oppDepositsPromised : Option Float
  deriving Repr, Inhabited

def depositKey (d : Deposit) : Key := [kS d.opportunityId, kS d.depositType]

/-- groupby(OpportunityId, DepositType).sum(DepositAmount) (`data.py:235`). -/
def promisedByType (xs : List Deposit) : List Promised :=
  (groupBy depositKey xs).filterMap (fun (_, g) =>
    g.head?.map (fun d => { opportunityId := d.opportunityId, depositType := d.depositType,
                            oppDepositsPromised := sumF (g.map (·.depositAmount)) }))

/-- `add_deposits_promised_by_type` (`data.py:224-238`). -/
def addDepositsPromisedByType (opps : List Opp) (deps : List Deposit) : List TypeLevel :=
  let agg := promisedByType (treasuryNormalization (timedDeposits deps))
  (leftJoin oppKey (fun p => [kS p.opportunityId]) opps agg).map (fun (o, p) =>
    { opp := o, depositType := p.bind (·.depositType),
      oppDepositsPromised := (p.bind (·.oppDepositsPromised)).getD 0.0 })

/-! ## Core reshaping and latest selection (`data.py:303-317`, `:364-376`) -/

/-- `stack(5, ...)`: five balances into four bucket names (`data.py:307-315`). -/
def convertToLong (xs : List Balances) : List CoreLong :=
  xs.flatMap (fun b =>
    [ ⟨b.datePartition, b.relationshipGuid, "ZeroInterestDemand", b.zeroInterestDepositBalance⟩,
      ⟨b.datePartition, b.relationshipGuid, "InterestBearingDemand", b.interestBearingDepositBalance⟩,
      ⟨b.datePartition, b.relationshipGuid, "TimedDeposit", b.timedDepositBalance⟩,
      ⟨b.datePartition, b.relationshipGuid, "InterestBearingDemand", b.treasuryInterestBearingBalance⟩,
      ⟨b.datePartition, b.relationshipGuid, "TreasuryHybrid", b.treasuryHybridBalance⟩ ])

/-- Core reshaping (`data.py:364-367`): stack, then Balance > 0. -/
def coreReshaping (xs : List Balances) : List CoreLong :=
  filter3 (fun c => gtZero c.balance) (convertToLong xs)

def coreLongPart (c : CoreLong) : Key := [kS c.relationshipGuid, kS (some c.depositType)]

/-- Core latest selection (`data.py:371-373`): rank() by DatePartition DESC. -/
def coreLatest (xs : List CoreLong) : List CoreLong :=
  rankTop maxI coreLongPart (·.datePartition) xs

/-- `add_summary_columns_to_core_deposits` (`data.py:189-202`) then
`LastCoreBalancePerDepositType > 0` (`data.py:416`). -/
def coreSummary (xs : List CoreLong) : List CoreFinal :=
  let totKey := fun (c : CoreLong) => ([kS c.relationshipGuid, kI c.datePartition] : Key)
  let tot := (groupBy totKey xs).filterMap (fun (_, g) =>
    g.head?.map (fun c => (c.relationshipGuid, c.datePartition, sumF (g.map (·.balance)))))
  let typeKey := fun (c : CoreLong) => ([kS c.relationshipGuid, kI c.datePartition, kS (some c.depositType)] : Key)
  let per := (groupBy typeKey xs).filterMap (fun (_, g) =>
    g.head?.map (fun c => (c.relationshipGuid, c.datePartition, c.depositType, sumF (g.map (·.balance)))))
  let joined := leftJoin (fun (t : Option String × Option Int × Option Float) => [kS t.1, kI t.2.1])
    (fun (p : Option String × Option Int × String × Option Float) => [kS p.1, kI p.2.1]) tot per
  let out := joined.map (fun (t, p) =>
    ({ relationshipGuid := t.1, lastRaRunDate := t.2.1, lastCoreBalanceAllDeposits := t.2.2,
       depositType := p.map (·.2.2.1), lastCoreBalancePerDepositType := p.bind (·.2.2.2) } : CoreFinal))
  filter3 (fun c => gtZero c.lastCoreBalancePerDepositType) out

/-! ## Time-series weighting (`data.py:162-186`) -/

/-- DaysInEffect: lag over DaysAgo ASC within (RelationshipGuid, DepositType).
After grouping, non-null DaysAgo values in one partition are distinct (distinct
8-digit partitions are distinct dates), so the lagged value is the largest
strictly smaller DaysAgo; NULL DaysAgo sorts first and yields NULL. -/
def daysInEffect (part : List (Option Int)) (a : Option Int) : Option Int :=
  match a with
  | none => none
  | some x =>
    match maxI (part.filter (fun y => isTrue (lt3 y (some x)))) with
    | some p => some (x - p)
    | none => some x

def timeSeriesWeighting (today : Date) (lookback : Int) (xs : List CoreLong) : List TimeSeries :=
  let longAgo := (today.addDays (-lookback)).yyyymmdd
  let recent := filter3 (fun c => le3 (some longAgo) c.datePartition) xs
  let key := fun (c : CoreLong) => ([kS c.relationshipGuid, kS (some c.depositType), kI c.datePartition] : Key)
  let stats := (groupBy key recent).filterMap (fun (_, g) =>
    g.head?.map (fun c =>
      let dpd := partitionToDate c.datePartition
      (c.relationshipGuid, c.depositType, c.datePartition, sumF (g.map (·.balance)), dpd, datediff (some today) dpd)))
  stats.map (fun (r, t, dp, bal, dpd, ago) =>
    let part := (stats.filter (fun s => s.1 == r && s.2.1 == t)).map (·.2.2.2.2.2)
    { relationshipGuid := r, depositType := t, datePartition := dp,
      coreBalancePerDepositProductType := bal, datePartitionDate := dpd, daysAgo := ago,
      daysInEffect := daysInEffect part ago })

/-! ## Users, regions, relationships (`data.py:349-353`, `:379-380`) -/

def latestUsers (pick : List User → Option User) (xs : List User) : List User :=
  rowNumberTop pick maxI (fun u => [kS u.userId]) (·.datePartition) xs

def latestRegions (pick : List Region → Option Region) (xs : List Region) : List Region :=
  rowNumberTop pick maxI (fun r => [kS r.regionId]) (·.datePartition) xs

def ownerRegions (users : List User) (regions : List Region) : List OwnerRegion :=
  (innerJoin (fun u => [kS u.userHomeRegionId]) (fun r => [kS r.regionId]) users regions).map
    (fun (u, r) => ⟨u.userId, r.regionName⟩)

def latestRelationships (pick : List Relationship → Option Relationship) (xs : List Relationship) :
    List Relationship :=
  rowNumberTop pick maxI (fun r => [kS r.relationshipId]) (·.datePartition) xs

/-! ## Joins (`data.py:419-422`) -/

def joinOwner (xs : List TypeLevel) (owners : List OwnerRegion) : List (TypeLevel × Option OwnerRegion) :=
  leftJoin (fun t => [kS t.opp.ownerId]) (fun o => [kS o.ownerId]) xs owners

def joinRelationship (xs : List (TypeLevel × Option OwnerRegion)) (rels : List Relationship) :
    List ((TypeLevel × Option OwnerRegion) × Option Relationship) :=
  leftJoin (fun t => [kS t.1.opp.relationshipGuid]) (fun r => [kS r.relationshipId]) xs rels

def joinCore (xs : List ((TypeLevel × Option OwnerRegion) × Option Relationship)) (core : List CoreFinal) :
    List D2PRow :=
  (leftJoin (fun t => [kS t.1.1.opp.relationshipGuid, kS t.1.1.depositType])
    (fun c => [kS c.relationshipGuid, kS c.depositType]) xs core).map
    (fun (((tl, o), r), c) => ⟨tl, o, r, c⟩)

def enrich (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal) : List D2PRow :=
  joinCore (joinRelationship (joinOwner tl owners) rels) core

def d2pKey (r : D2PRow) : Key := [kS r.tl.opp.opportunityId, kS r.tl.depositType]

/-- `forstats = d2p ⋈ cda_stats` on (RelationshipGuid, DepositType) (`data.py:422`). -/
def forstats (d2p : List D2PRow) (ts : List TimeSeries) : List StatRow :=
  (leftJoin (fun r => [kS r.tl.opp.relationshipGuid, kS r.tl.depositType])
    (fun t => [kS t.relationshipGuid, kS (some t.depositType)]) d2p ts).map (fun (r, t) =>
    { opportunityId := r.tl.opp.opportunityId, depositType := r.tl.depositType,
      closeDate := r.tl.opp.opportunityCloseDate,
      datePartitionDate := t.bind (·.datePartitionDate),
      balance := t.bind (·.coreBalancePerDepositProductType),
      daysInEffect := t.bind (·.daysInEffect) })

/-! ## Delivery start (`data.py:241-265`) -/

def statKey (s : StatRow) : Key := [kS s.opportunityId, kS s.depositType]
def dateAtom (d : Option Date) : Option Atom := kI (d.map (·.day))

/-- Candidate set: close < core date ≤ close + 36·30 days (`data.py:252-255`). -/
def deliveryWindow (months : Int) (xs : List StatRow) : List StatRow :=
  filter3 (fun s => and3 (lt3 s.closeDate s.datePartitionDate)
    (le3 s.datePartitionDate (dateAdd s.closeDate (months * 30)))) xs

def deliveryStart (window : List StatRow) : List StartStat :=
  let mins := (groupBy statKey window).filterMap (fun (_, g) =>
    g.head?.map (fun s => (s.opportunityId, s.depositType,
      (minI (g.map (fun x => x.datePartitionDate.map (·.day)))).map Date.mk)))
  (leftJoin (fun (m : Option String × Option String × Option Date) => [dateAtom m.2.2, kS m.1, kS m.2.1])
    (fun s => [dateAtom s.datePartitionDate, kS s.opportunityId, kS s.depositType]) mins window).map
    (fun (m, s) => { opportunityId := m.1, depositType := m.2.1, deliveryWindowStart := m.2.2,
                     startingBalance := s.bind (·.balance) })

/-! ## Window statistics and weighted average (`data.py:268-300`) -/

def sumI (xs : List (Option Int)) : Option Int :=
  match xs.filterMap id with
  | [] => none
  | y :: ys => some (ys.foldl (· + ·) y)

/-- sum(balance × DaysInEffect) / sum(DaysInEffect) (`data.py:278-280`). -/
def weightedAverage (g : List StatRow) : Option Float :=
  divF (sumF (g.map (fun s => mulF s.balance (s.daysInEffect.map Float.ofInt))))
       ((sumI (g.map (·.daysInEffect))).map Float.ofInt)

/-- Rows strictly inside a fixed 30-day-month window (`data.py:274-276`). -/
def windowRows (months : Int) (xs : List StatRow) : List StatRow :=
  filter3 (fun s => and3 (lt3 s.closeDate s.datePartitionDate)
    (lt3 s.datePartitionDate (dateAdd s.closeDate (months * 30)))) xs

def outKey (o : Out) : Key := d2pKey o.row

def setWindow (months : Int) (o : Out) (f : WindowStat → WindowStat) : Out :=
  if months == 6 then { o with w6 := f o.w6 }
  else if months == 12 then { o with w12 := f o.w12 }
  else if months == 24 then { o with w24 := f o.w24 }
  else { o with w36 := f o.w36 }

/-- `calculate_delivery_window_stats` (`data.py:268-300`). -/
def windowStatistics (months : Int) (window : List StatRow) (xs : List Out) : List Out :=
  let data := windowRows months window
  let groups := groupBy statKey data
  let avg := groups.map (fun (k, g) => (k, weightedAverage g))
  let mx := groups.map (fun (k, g) => (k, maxF (g.map (·.balance))))
  let ends0 := groups.filterMap (fun (_, g) => g.head?.map (fun s =>
    (s.opportunityId, s.depositType, (maxI (g.map (fun x => x.datePartitionDate.map (·.day)))).map Date.mk)))
  let ends := (leftJoin (fun (e : Option String × Option String × Option Date) => [dateAtom e.2.2, kS e.1, kS e.2.1])
    (fun s => [dateAtom s.datePartitionDate, kS s.opportunityId, kS s.depositType]) ends0 data).map
    (fun (e, s) => (([kS e.1, kS e.2.1] : Key), s.bind (·.balance), e.2.2))
  let s1 := (leftJoin outKey Prod.fst xs avg).map (fun p =>
    setWindow months p.1 (fun w => { w with avg := p.2.bind (·.2) }))
  let s2 := (leftJoin outKey Prod.fst s1 mx).map (fun p =>
    setWindow months p.1 (fun w => { w with max := p.2.bind (·.2) }))
  (leftJoin outKey (·.1) s2 ends).map (fun p =>
    setWindow months p.1 (fun w => { w with ending := p.2.bind (·.2.1), windowEnd := p.2.bind (·.2.2) }))

/-! ## String handling (`data.py:439`, `helpers.py:813-843`) -/

/-- SPECIAL_CHARS_CSV_WRITE applied by sequential regexp_replace; every key is a
single character or the class `[\r\n]`, so it is a per-character map. -/
def specialChar (c : Char) : Char :=
  if c == '"' then '\''
  else if c == '•' then '*'
  else if c == '“' || c == '”' || c == '‘' || c == '’' then '\''
  else if c == '\r' || c == '\n' then '\''
  else if c == '—' || c == '–' then '\''
  else c

def replaceSpecialChars (s : Option String) : Option String := s.map (·.map specialChar)

def stringHandling (o : Out) : Out :=
  let tl := o.row.tl
  { o with row := { o.row with
      tl := { tl with opp := { tl.opp with opportunityName := replaceSpecialChars tl.opp.opportunityName } },
      ra := o.row.ra.map (fun r => { r with relationshipName := replaceSpecialChars r.relationshipName }) } }

end D2P

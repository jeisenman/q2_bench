import DeliveryToPromise.RowTheorems

/-
`spec = pipeline`.

The pipeline (`Stages.lean`, `Pipeline.lean`) follows the source step by step:
five WHERE clauses, a re-typing projection, a window WHERE, an extraction
WHERE, a timed-deposit WHERE, a normalization projection, a stack, a positive
WHERE and three successive left joins.

The specification below states the same job declaratively, as one query block
per stage: a single WHERE with the SQL AND of every predicate, a single
SELECT ... WHERE for deposits, a single FROM-stack-WHERE for core balances and
one nested comprehension for the three enrichment joins. `runD2P_eq_spec` and
`reportingPath_eq_spec` prove the two programs equal for all inputs and every
tie choice.

Floating-point stages (sums, averages, maxima) are the same Lean functions on
both sides, so the theorem says nothing about their real-number accuracy.
-/
namespace D2P

/-! ## Opportunity filter and history window as one WHERE -/

/-- The full eligibility predicate of `filter_account_level` (`data.py:129-140`). -/
def eligible (today : Date) (lookback : Int) (r : AccountRow String) : Bool3 :=
  let c := retypeCloseDate r
  and3 (or3 (gtZero r.opportunityOtherIncome) (gtZero r.opportunityDepositAverageBalance)) <|
  and3 (eq3 r.opportunityStageStatus (some "ClosedWon")) <|
  and3 (not3 r.opportunityIsDeleted) <|
  and3 (eq3 r.scenarioType (some "Pipeline")) <|
  and3 (some r.relationshipId.isSome) <|
  and3 (lt3 (daysSinceClose today c) (some lookback)) (le3 (some 0) (daysSinceClose today c))

def specFilterAccountLevel (today : Date) (lookback : Int) (xs : List (AccountRow String)) : List (AccountRow Date) :=
  (filter3 (eligible today lookback) xs).map retypeCloseDate

theorem filterAccountLevel_eq_spec (today : Date) (lookback : Int) (xs : List (AccountRow String)) :
    filterAccountLevel today lookback xs = specFilterAccountLevel today lookback xs := by
  simp only [filterAccountLevel, historyWindow, opportunityFilter, specFilterAccountLevel, filter3_map,
    filter3_filter3]
  congr 1
  apply filter3_congr
  intro r
  simp only [eligible, isTrue_and3, Bool.and_assoc, Bool.and_comm, Bool.and_left_comm]

/-! ## Deposit extraction, timed deposits and normalization as one SELECT ... WHERE -/

def normalizeDeposit (d : Deposit) : Deposit := { d with depositType := normalizeType d.depositType }

/-- `SELECT normalize(toDeposit(r)) WHERE AccountType = 'Deposit' AND timed(r)`. -/
def specDeposits (xs : List (AccountRow Date)) : List Deposit :=
  (filter3 (fun r => and3 (timedPredicate (toDeposit r)) (eq3 r.accountType (some "Deposit"))) xs).map
    (fun r => normalizeDeposit (toDeposit r))

theorem deposits_eq_spec (xs : List (AccountRow Date)) :
    treasuryNormalization (timedDeposits (depositExtraction xs)) = specDeposits xs := by
  simp only [treasuryNormalization, timedDeposits, depositExtraction, specDeposits, filter3_map,
    filter3_filter3, List.map_map]
  rfl

def specAddDepositsPromisedByType (opps : List Opp) (rows : List (AccountRow Date)) : List TypeLevel :=
  (leftJoin oppKey (fun p => [kS p.opportunityId]) opps (promisedByType (specDeposits rows))).map (fun (o, p) =>
    { opp := o, depositType := p.bind (·.depositType),
      oppDepositsPromised := (p.bind (·.oppDepositsPromised)).getD 0.0 })

theorem addDeposits_eq_spec (opps : List Opp) (rows : List (AccountRow Date)) :
    addDepositsPromisedByType opps (depositExtraction rows) = specAddDepositsPromisedByType opps rows := by
  simp only [addDepositsPromisedByType, specAddDepositsPromisedByType, deposits_eq_spec]

/-! ## Core reshaping as one FROM-stack-WHERE -/

def buckets (b : Balances) : List CoreLong :=
  [ ⟨b.datePartition, b.relationshipGuid, "ZeroInterestDemand", b.zeroInterestDepositBalance⟩,
    ⟨b.datePartition, b.relationshipGuid, "InterestBearingDemand", b.interestBearingDepositBalance⟩,
    ⟨b.datePartition, b.relationshipGuid, "TimedDeposit", b.timedDepositBalance⟩,
    ⟨b.datePartition, b.relationshipGuid, "InterestBearingDemand", b.treasuryInterestBearingBalance⟩,
    ⟨b.datePartition, b.relationshipGuid, "TreasuryHybrid", b.treasuryHybridBalance⟩ ]

def specCoreReshaping (xs : List Balances) : List CoreLong :=
  xs.flatMap (fun b => filter3 (fun c => gtZero c.balance) (buckets b))

theorem coreReshaping_eq_spec (xs : List Balances) : coreReshaping xs = specCoreReshaping xs := by
  simp only [coreReshaping, convertToLong, specCoreReshaping, filter3, List.filter_flatMap, buckets]

/-! ## The three enrichment joins as one comprehension -/

def specEnrich (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal) : List D2PRow :=
  tl.flatMap fun t =>
    (optMatches [kS t.opp.ownerId] (fun o : OwnerRegion => [kS o.ownerId]) owners).flatMap fun o =>
      (optMatches [kS t.opp.relationshipGuid] (fun r : Relationship => [kS r.relationshipId]) rels).flatMap fun r =>
        (optMatches [kS t.opp.relationshipGuid, kS t.depositType]
          (fun c : CoreFinal => [kS c.relationshipGuid, kS c.depositType]) core).map fun c => ⟨t, o, r, c⟩

theorem enrich_eq_spec (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal) : enrich tl owners rels core = specEnrich tl owners rels core := by
  simp only [enrich, joinCore, joinRelationship, joinOwner, leftJoin, specEnrich, List.map_flatMap,
    List.flatMap_assoc, List.flatMap_map, List.map_map]
  rfl

/-! ## The composed specification -/

def specAfterTypeLevel (typeLevel : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (coreFinal : List CoreFinal) (ts : List TimeSeries) : List Out :=
  let d2p := specEnrich typeLevel owners rels coreFinal
  let window := deliveryWindow 36 (forstats d2p ts)
  let start := (leftJoin d2pKey (fun s => [kS s.opportunityId, kS s.depositType]) d2p (deliveryStart window)).map
    (fun p => ({ row := p.1, start := p.2 } : Out))
  (statsChain window start).map stringHandling

/-- The specification of `DeliveryToPromise._run`. -/
def specRunD2P (picks : Picks) (today : Date) (inp : Inputs) : Job (List Out) := do
  let (some accountLevel, some balancesRaw, some relationshipsRaw, some regionsRaw, some usersRaw) :=
      (inp.accountLevel, inp.aggregateBalances, inp.relationships, inp.regions, inp.users)
    | throw (.exit "missing required dataset")
  let owners := ownerRegions (latestUsers picks.user usersRaw) (latestRegions picks.region regionsRaw)
  let coreLong := specCoreReshaping balancesRaw
  let core := coreLatest coreLong
  if core.length < 1 then throw (.exit "no positive core balances")
  let rels := latestRelationships picks.relationship relationshipsRaw
  let filtered := specFilterAccountLevel today LOOKBACK_DAYS accountLevel
  let opps := representative picks.opp (filtered.map selectOpp)
  if opps.length < 1 then throw (.exit "no remaining opportunities")
  let typeLevel := specAddDepositsPromisedByType opps filtered
  let ts := timeSeriesWeighting today LOOKBACK_DAYS coreLong
  staleGuard (maxI (core.map (·.datePartition))) (maxI (rels.map (·.datePartition)))
  pure (specAfterTypeLevel typeLevel owners rels (coreSummary core) ts)

theorem afterTypeLevel_eq_spec (typeLevel : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (coreFinal : List CoreFinal) (ts : List TimeSeries) :
    afterTypeLevel typeLevel owners rels coreFinal ts = specAfterTypeLevel typeLevel owners rels coreFinal ts := by
  simp only [afterTypeLevel, specAfterTypeLevel, enrich_eq_spec]

/-- **spec = pipeline** for DeliveryToPromiseData: for every input, run date and
tie choice, the step-by-step job equals the single-block specification,
including which early exit fires. -/
theorem runD2P_eq_spec (picks : Picks) (today : Date) (inp : Inputs) :
    runD2P picks today inp = specRunD2P picks today inp := by
  simp only [runD2P, specRunD2P, coreReshaping_eq_spec, filterAccountLevel_eq_spec, addDeposits_eq_spec,
    afterTypeLevel_eq_spec]
  rfl

def specReportingPath (picks : Picks) (today : Date) (inp : Inputs) : Job (List PRow) :=
  match specRunD2P picks today inp with
  | .ok rows => runReport .int64 (some (rows.map outToPandas))
  | .error (.exit _) => runReport .int64 none
  | .error (.error e) => .error (.error e)

/-- **spec = pipeline** for the 50-column report. -/
theorem reportingPath_eq_spec (picks : Picks) (today : Date) (inp : Inputs) :
    reportingPath picks today inp = specReportingPath picks today inp := by
  simp only [reportingPath, specReportingPath, runD2P_eq_spec]
  rfl

end D2P

import DeliveryToPromise.Stages

/-
`DeliveryToPromise._run` (`data.py:329-440`) composed from the stage functions,
in source order, with its early exits as `Except Stop`.

Inputs are the five frames *after* downloader as-of and minor-version selection
(`data.py:337-340`); those selectors are modelled separately in `Selection.lean`.
-/
namespace D2P

inductive Stop where
  /-- `log_info_and_exit` / `log_empty_dataset_and_exit`: no output dataset. -/
  | exit (reason : String)
  /-- An exception escapes the job. -/
  | error (kind : String)
  deriving Repr, DecidableEq, Inhabited

abbrev Job (α : Type) := Except Stop α

/-- The five direct inputs; `none` is a missing required dataset. -/
structure Inputs where
  accountLevel : Option (List (AccountRow String))
  aggregateBalances : Option (List Balances)
  relationships : Option (List Relationship)
  regions : Option (List Region)
  users : Option (List User)
  deriving Inhabited

/-- Tie choices for every row_number selection (Spark leaves them unspecified). -/
structure Picks where
  opp : List Opp → Option Opp := firstPick
  user : List User → Option User := firstPick
  region : List Region → Option Region := firstPick
  relationship : List Relationship → Option Relationship := firstPick

def LOOKBACK_DAYS : Int := 1096

/-- Global stale-core guard (`data.py:407-413`). Python compares `int < int`;
`None` (an empty or all-NULL side) raises TypeError. -/
def staleGuard : Option Int → Option Int → Job Unit
  | some a, some r => if a < r then throw (.exit "stale aggregates") else pure ()
  | _, _ => throw (.error "TypeError")

def statsChain (window : List StatRow) (start : List Out) : List Out :=
  windowStatistics 36 window (windowStatistics 24 window (windowStatistics 12 window (windowStatistics 6 window start)))

/-- `data.py:418-439`: enrichment joins, delivery start, the four windows and
string handling, after every early exit has been passed. -/
def afterTypeLevel (typeLevel : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (coreFinal : List CoreFinal) (ts : List TimeSeries) : List Out :=
  let d2p := enrich typeLevel owners rels coreFinal
  let window := deliveryWindow 36 (forstats d2p ts)
  let start := (leftJoin d2pKey (fun s => [kS s.opportunityId, kS s.depositType]) d2p (deliveryStart window)).map
    (fun p => ({ row := p.1, start := p.2 } : Out))
  (statsChain window start).map stringHandling

/-- `DeliveryToPromise._run`. `today` is `activity.window_start_date_partition`. -/
def runD2P (picks : Picks) (today : Date) (inp : Inputs) : Job (List Out) := do
  -- data.py:333-334
  let (some accountLevel, some balancesRaw, some relationshipsRaw, some regionsRaw, some usersRaw) :=
      (inp.accountLevel, inp.aggregateBalances, inp.relationships, inp.regions, inp.users)
    | throw (.exit "missing required dataset")
  -- data.py:349-353
  let owners := ownerRegions (latestUsers picks.user usersRaw) (latestRegions picks.region regionsRaw)
  -- data.py:358-373
  let coreLong := coreReshaping balancesRaw
  let core := coreLatest coreLong
  -- data.py:375-376
  if core.length < 1 then throw (.exit "no positive core balances")
  -- data.py:379-380
  let rels := latestRelationships picks.relationship relationshipsRaw
  -- data.py:385-390
  let filtered := filterAccountLevel today LOOKBACK_DAYS accountLevel
  let opps := representative picks.opp (filtered.map selectOpp)
  -- data.py:392-393
  if opps.length < 1 then throw (.exit "no remaining opportunities")
  -- data.py:395-398
  let typeLevel := addDepositsPromisedByType opps (depositExtraction filtered)
  -- data.py:403
  let ts := timeSeriesWeighting today LOOKBACK_DAYS coreLong
  -- data.py:407-413
  staleGuard (maxI (core.map (·.datePartition))) (maxI (rels.map (·.datePartition)))
  -- data.py:415-439
  pure (afterTypeLevel typeLevel owners rels (coreSummary core) ts)

end D2P

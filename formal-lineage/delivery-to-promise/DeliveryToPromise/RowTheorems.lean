import DeliveryToPromise.Theorems

/-
Row-level guarantees of the D2P transform: the representative row, the
enrichment joins, the statistics joins, and the early exits.
-/
namespace D2P

/-! ## dedup and groupBy -/

theorem mem_dedup {K} [BEq K] [LawfulBEq K] {a : K} : ∀ {l : List K}, a ∈ dedup l ↔ a ∈ l
  | [] => by simp [dedup]
  | k :: ks => by
    unfold dedup
    split
    · rename_i h
      have hk : k ∈ ks := List.contains_iff_mem.mp h
      rw [mem_dedup]
      constructor
      · intro h'; exact List.mem_cons_of_mem _ h'
      · intro h'
        rcases List.mem_cons.mp h' with rfl | h'
        · exact hk
        · exact h'
    · simp only [List.mem_cons, mem_dedup]

theorem nodup_dedup {K} [BEq K] [LawfulBEq K] : ∀ (l : List K), (dedup l).Nodup
  | [] => List.Pairwise.nil
  | k :: ks => by
    unfold dedup
    split
    · exact nodup_dedup ks
    · rename_i h
      refine List.nodup_cons.mpr ⟨?_, nodup_dedup ks⟩
      rw [mem_dedup]; intro hk; exact h (List.contains_iff_mem.mpr hk)

theorem mem_groupBy {α K} [BEq K] [LawfulBEq K] {key : α → K} {xs : List α} {k : K} {g : List α}
    (h : (k, g) ∈ groupBy key xs) : g = xs.filter (fun x => key x == k) ∧ k ∈ xs.map key := by
  simp only [groupBy, groupKeys, List.mem_map] at h
  obtain ⟨k', hk', heq⟩ := h
  cases heq
  exact ⟨rfl, mem_dedup.mp hk'⟩

/-! ## maxBy picks a present value -/

theorem foldl_max_mem {α} (f : α → α → α) (hf : ∀ a b, f a b = a ∨ f a b = b) :
    ∀ (m : α) (ys : List α), ys.foldl f m ∈ m :: ys
  | m, [] => by simp
  | m, y :: ys => by
    simp only [List.foldl_cons]
    have ih := foldl_max_mem f hf (f m y) ys
    rcases hf m y with h | h <;> rw [h] at ih ⊢
    · rcases List.mem_cons.mp ih with h' | h'
      · rw [h']; exact List.mem_cons_self
      · exact List.mem_cons_of_mem _ (List.mem_cons_of_mem _ h')
    · exact List.mem_cons_of_mem _ ih

theorem maxBy_cases {α} (lt : α → α → Bool) (l : List (Option α)) :
    (maxBy lt l = none ∧ ∀ o ∈ l, o = none) ∨ (∃ m, maxBy lt l = some m ∧ some m ∈ l) := by
  unfold maxBy
  cases hf : l.filterMap id with
  | nil =>
    left
    refine ⟨rfl, fun o ho => ?_⟩
    have := List.filterMap_eq_nil_iff.mp hf o ho
    simpa using this
  | cons y ys =>
    right
    refine ⟨_, rfl, ?_⟩
    have hmem := foldl_max_mem (fun m z => if lt m z then z else m)
      (fun a b => by by_cases h : lt a b <;> simp [h]) y ys
    rw [← hf] at hmem
    obtain ⟨a, ha, hid⟩ := List.mem_filterMap.mp hmem
    simp only [id] at hid
    rw [← hid]; exact ha

/-! ## rank()/row_number() = 1 -/

section Window
variable {α K O : Type} [BEq K] [LawfulBEq K] [BEq O] [LawfulBEq O]

/-- rank() = 1 retains at least one row of every partition present in the input
(for an order whose best value is a present value, or NULL when all are NULL). -/
theorem rankTop_covers (lt : O → O → Bool) (part : α → K) (ord : α → Option O) (xs : List α)
    (x : α) (hx : x ∈ xs) : ∃ y ∈ rankTop (maxBy lt) part ord xs, part y = part x := by
  let g := xs.filter (fun y => part y == part x)
  have hxg : x ∈ g := List.mem_filter.mpr ⟨hx, by simp⟩
  have hsame : ∀ y ∈ xs, part y = part x → xs.filter (fun z => part z == part y) = g := by
    intro y _ h; simp [g, h]
  rcases maxBy_cases lt (g.map ord) with ⟨hb, hall⟩ | ⟨m, hb, hm⟩
  · refine ⟨x, List.mem_filter.mpr ⟨hx, ?_⟩, rfl⟩
    have : ord x = none := hall _ (List.mem_map_of_mem hxg)
    rw [hsame x hx rfl, hb, this]; rfl
  · obtain ⟨y, hyg, hy⟩ := List.mem_map.mp hm
    have hyxs : y ∈ xs := (List.mem_filter.mp hyg).1
    have hpy : part y = part x := by simpa using (List.mem_filter.mp hyg).2
    refine ⟨y, List.mem_filter.mpr ⟨hyxs, ?_⟩, hpy⟩
    rw [hsame y hyxs hpy, hb, hy]; simp

omit [LawfulBEq K] [LawfulBEq O] in
theorem rankTop_sub (best : List (Option O) → Option O) (part : α → K) (ord : α → Option O) (xs : List α) :
    ∀ y ∈ rankTop best part ord xs, y ∈ xs := fun _ h => (List.mem_filter.mp h).1

/-- A tie-breaking rule: returns a member, and returns something for nonempty input. -/
structure LawfulPick (pick : List α → Option α) : Prop where
  mem : ∀ l y, pick l = some y → y ∈ l
  total : ∀ l, l ≠ [] → (pick l).isSome

theorem firstPick_lawful : LawfulPick (α := α) firstPick where
  mem := fun l y h => by cases l with
    | nil => simp [firstPick] at h
    | cons a t => simp [firstPick] at h; subst h; exact List.mem_cons_self
  total := fun l h => by cases l with
    | nil => exact absurd rfl h
    | cons a t => rfl

omit [LawfulBEq K] [LawfulBEq O] in
theorem rowNumberTop_eq (pick : List α → Option α) (best : List (Option O) → Option O)
    (part : α → K) (ord : α → Option O) (xs : List α) :
    rowNumberTop pick best part ord xs =
      (groupKeys part (rankTop best part ord xs)).filterMap
        (fun k => pick ((rankTop best part ord xs).filter (fun y => part y == k))) := by
  simp [rowNumberTop, topGroups, groupBy, List.filterMap_map, Function.comp_def]

theorem filterMap_keys_unique (part : α → K) (f : K → Option α) (hf : ∀ k y, f k = some y → part y = k)
    (k : K) : ∀ (ks : List K), ks.Nodup → ((ks.filterMap f).filter (fun y => part y == k)).length ≤ 1
  | [], _ => by simp
  | k' :: rest, hnd => by
    have ⟨hnot, hrest⟩ := List.nodup_cons.mp hnd
    have ih := filterMap_keys_unique part f hf k rest hrest
    rw [List.filterMap_cons]
    cases hfk : f k' with
    | none => exact ih
    | some y =>
      simp only [List.filter_cons]
      by_cases hy : part y = k
      · have hzero : ((rest.filterMap f).filter (fun z => part z == k)) = [] := by
          apply List.filter_eq_nil_iff.mpr
          intro z hz hzk
          obtain ⟨k'', hk'', hfz⟩ := List.mem_filterMap.mp hz
          have h1 : part z = k'' := hf _ _ hfz
          have h2 : part y = k' := hf _ _ hfk
          have : k'' = k' := by rw [← h1, ← h2, hy]; simpa using hzk
          exact hnot (this ▸ hk'')
        simp [hy, hzero]
      · simp [hy]; exact ih

omit [LawfulBEq K] [LawfulBEq O] in
/-- row_number() = 1: output rows are input rows. -/
theorem rowNumberTop_sub (pick : List α → Option α) (hp : LawfulPick pick)
    (best : List (Option O) → Option O) (part : α → K) (ord : α → Option O) (xs : List α) :
    ∀ y ∈ rowNumberTop pick best part ord xs, y ∈ xs := by
  intro y hy
  rw [rowNumberTop_eq] at hy
  obtain ⟨k, _, hk⟩ := List.mem_filterMap.mp hy
  exact rankTop_sub best part ord xs y (List.mem_filter.mp (hp.mem _ _ hk)).1

omit [LawfulBEq O] in
/-- row_number() = 1: at most one row per partition key, whatever the tie choice. -/
theorem rowNumberTop_unique (pick : List α → Option α) (hp : LawfulPick pick)
    (best : List (Option O) → Option O) (part : α → K) (ord : α → Option O) (xs : List α) (k : K) :
    ((rowNumberTop pick best part ord xs).filter (fun y => part y == k)).length ≤ 1 := by
  rw [rowNumberTop_eq]
  apply filterMap_keys_unique part _ _ k _ (nodup_dedup _)
  intro k' y h
  simpa using (List.mem_filter.mp (hp.mem _ _ h)).2

/-- row_number() = 1 by `maxBy`: every partition present in the input keeps a row. -/
theorem rowNumberTop_covers (pick : List α → Option α) (hp : LawfulPick pick)
    (lt : O → O → Bool) (part : α → K) (ord : α → Option O) (xs : List α) (x : α) (hx : x ∈ xs) :
    ∃ y ∈ rowNumberTop pick (maxBy lt) part ord xs, part y = part x := by
  obtain ⟨y, hy, hpy⟩ := rankTop_covers lt part ord xs x hx
  rw [rowNumberTop_eq]
  let grp := (rankTop (maxBy lt) part ord xs).filter (fun z => part z == part y)
  have hne : grp ≠ [] := List.ne_nil_of_mem (List.mem_filter.mpr ⟨hy, by simp⟩)
  obtain ⟨z, hz⟩ := Option.isSome_iff_exists.mp (hp.total grp hne)
  have hpz : part z = part y := by simpa using (List.mem_filter.mp (hp.mem _ _ hz)).2
  refine ⟨z, List.mem_filterMap.mpr ⟨part y, ?_, hz⟩, hpz.trans hpy⟩
  exact mem_dedup.mpr (List.mem_map_of_mem hy)

end Window

/-! ## Representative opportunity (`data.py:390`) -/

theorem kS_inj {a b : Option String} (h : kS a = kS b) : a = b := by
  cases a <;> cases b <;> simp_all [kS]

/-- `get_largest_entry_by_value(..., F.row_number)` keeps exactly one row per
OpportunityId present in its input, and only input rows, for every lawful
choice among tied OppDepositsPromisedAllTypes values. -/
theorem representative_exactly_one (pick : List Opp → Option Opp) (hp : LawfulPick pick) (xs : List Opp) :
    (∀ y ∈ representative pick xs, y ∈ xs) ∧
    (∀ x ∈ xs, ∃ y ∈ representative pick xs, y.opportunityId = x.opportunityId) ∧
    (∀ k, ((representative pick xs).filter (fun y => oppKey y == k)).length ≤ 1) := by
  unfold representative
  refine ⟨rowNumberTop_sub pick hp maxI oppKey _ xs, fun x hx => ?_,
    rowNumberTop_unique pick hp maxI oppKey _ xs⟩
  obtain ⟨y, hy, h⟩ := rowNumberTop_covers pick hp (fun a b : Int => decide (a < b)) oppKey
    (fun o => o.oppDepositsPromisedAllTypes.map sparkDoubleKey) xs x hx
  refine ⟨y, hy, kS_inj ?_⟩
  simpa [oppKey] using h

/-! ## Promised deposits keep every opportunity (`data.py:236-237`) -/

theorem promised_keeps_opps (opps : List Opp) (deps : List Deposit) :
    (∀ o ∈ opps, ∃ t ∈ addDepositsPromisedByType opps deps, t.opp = o) ∧
    opps.length ≤ (addDepositsPromisedByType opps deps).length := by
  constructor
  · intro o ho
    obtain ⟨p, hp⟩ := leftJoin_mem oppKey (fun p : Promised => [kS p.opportunityId]) opps
      (promisedByType (treasuryNormalization (timedDeposits deps))) o ho
    exact ⟨_, List.mem_map_of_mem hp, rfl⟩
  · simp only [addDepositsPromisedByType, List.length_map]
    exact leftJoin_length_ge _ _ _ _

/-! ## Enrichment joins (`data.py:419-421`) -/

theorem enrich_keeps_rows (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal) : ∀ t ∈ tl, ∃ r ∈ enrich tl owners rels core, r.tl = t := by
  intro t ht
  obtain ⟨o, ho⟩ := leftJoin_mem _ (fun o : OwnerRegion => [kS o.ownerId]) tl owners t ht
  obtain ⟨r, hr⟩ := leftJoin_mem _ (fun r : Relationship => [kS r.relationshipId]) _ rels _ ho
  obtain ⟨c, hc⟩ := leftJoin_mem _ (fun c : CoreFinal => [kS c.relationshipGuid, kS c.depositType]) _ core _ hr
  exact ⟨_, List.mem_map_of_mem hc, rfl⟩

theorem enrich_length_ge (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal) : tl.length ≤ (enrich tl owners rels core).length := by
  simp only [enrich, joinCore, joinRelationship, joinOwner, List.length_map]
  exact Nat.le_trans (leftJoin_length_ge _ _ _ _) (Nat.le_trans (leftJoin_length_ge _ _ _ _) (leftJoin_length_ge _ _ _ _))

/-- With at most one owner, relationship and core row per join key, the
enrichment is row-for-row: no opportunity-type row dropped or duplicated. -/
theorem enrich_length_eq (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal)
    (hOwner : ∀ k, (owners.filter (fun o => joinKeyEq k [kS o.ownerId])).length ≤ 1)
    (hRel : ∀ k, (rels.filter (fun r => joinKeyEq k [kS r.relationshipId])).length ≤ 1)
    (hCore : ∀ k, (core.filter (fun c => joinKeyEq k [kS c.relationshipGuid, kS c.depositType])).length ≤ 1) :
    (enrich tl owners rels core).length = tl.length := by
  simp only [enrich, joinCore, joinRelationship, joinOwner, List.length_map]
  rw [leftJoin_length_eq _ _ _ _ (fun a _ => hCore _), leftJoin_length_eq _ _ _ _ (fun a _ => hRel _),
    leftJoin_length_eq _ _ _ _ (fun a _ => hOwner _)]

/-! ## Delivery statistics keep every row (`data.py:430-439`) -/

theorem setWindow_row (m : Int) (o : Out) (f : WindowStat → WindowStat) : (setWindow m o f).row = o.row := by
  unfold setWindow; split
  · rfl
  · split
    · rfl
    · split <;> rfl

theorem step_keeps_back {β} (m : Int) (kr : β → Key) (r : List β) (g : Out × Option β → WindowStat → WindowStat)
    (xs : List Out) (o : Out) (h : ∃ o1 ∈ xs, o1.row = o.row) :
    ∃ o' ∈ (leftJoin outKey kr xs r).map (fun p => setWindow m p.1 (g p)), o'.row = o.row := by
  obtain ⟨o1, h1, e1⟩ := h
  obtain ⟨b, hb⟩ := leftJoin_mem outKey kr xs r o1 h1
  exact ⟨_, List.mem_map_of_mem hb, (setWindow_row m o1 _).trans e1⟩

theorem step_length {β} (m : Int) (kr : β → Key) (r : List β) (g : Out × Option β → WindowStat → WindowStat)
    (xs : List Out) : xs.length ≤ ((leftJoin outKey kr xs r).map (fun p => setWindow m p.1 (g p))).length := by
  rw [List.length_map]; exact leftJoin_length_ge _ _ _ _

theorem windowStatistics_back (m : Int) (w : List StatRow) (xs : List Out) (o : Out)
    (h : ∃ o1 ∈ xs, o1.row = o.row) : ∃ o' ∈ windowStatistics m w xs, o'.row = o.row := by
  unfold windowStatistics
  exact step_keeps_back _ _ _ _ _ _ (step_keeps_back _ _ _ _ _ _ (step_keeps_back _ _ _ _ _ _ h))

theorem windowStatistics_length (m : Int) (w : List StatRow) (xs : List Out) :
    xs.length ≤ (windowStatistics m w xs).length := by
  unfold windowStatistics
  exact Nat.le_trans (Nat.le_trans (step_length _ _ _ _ _) (step_length _ _ _ _ _)) (step_length _ _ _ _ _)

/-- No opportunity–deposit-type row is dropped between the promised-deposit
join and the final output (`data.py:418-439`). -/
theorem afterTypeLevel_keeps (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal) (ts : List TimeSeries) :
    ∀ t ∈ tl, ∃ o ∈ afterTypeLevel tl owners rels core ts,
      o.row.tl.opp.opportunityId = t.opp.opportunityId ∧ o.row.tl.depositType = t.depositType := by
  intro t ht
  obtain ⟨r, hr, hrt⟩ := enrich_keeps_rows tl owners rels core t ht
  let d2p := enrich tl owners rels core
  let W := deliveryWindow 36 (forstats d2p ts)
  obtain ⟨s, hs⟩ := leftJoin_mem d2pKey (fun s : StartStat => [kS s.opportunityId, kS s.depositType]) d2p
    (deliveryStart W) r hr
  let start := (leftJoin d2pKey (fun s : StartStat => [kS s.opportunityId, kS s.depositType]) d2p (deliveryStart W)).map
    (fun p => ({ row := p.1, start := p.2 } : Out))
  have h0 : ({ row := r, start := s } : Out) ∈ start := List.mem_map_of_mem (f := fun p => ({ row := p.1, start := p.2 } : Out)) hs
  obtain ⟨o4, h4, e4⟩ := windowStatistics_back 36 W _ ⟨r, s, {}, {}, {}, {}⟩
    (windowStatistics_back 24 W _ _ (windowStatistics_back 12 W _ _ (windowStatistics_back 6 W start _ ⟨_, h0, rfl⟩)))
  refine ⟨stringHandling o4, List.mem_map_of_mem h4, ?_⟩
  have e : o4.row = r := e4
  show (stringHandling o4).row.tl.opp.opportunityId = _ ∧ (stringHandling o4).row.tl.depositType = _
  simp only [stringHandling, e, hrt, and_self]

theorem afterTypeLevel_length (tl : List TypeLevel) (owners : List OwnerRegion) (rels : List Relationship)
    (core : List CoreFinal) (ts : List TimeSeries) : tl.length ≤ (afterTypeLevel tl owners rels core ts).length := by
  unfold afterTypeLevel statsChain
  simp only [List.length_map]
  refine Nat.le_trans (enrich_length_ge tl owners rels core) ?_
  refine Nat.le_trans ?_ (windowStatistics_length _ _ _)
  refine Nat.le_trans ?_ (windowStatistics_length _ _ _)
  refine Nat.le_trans ?_ (windowStatistics_length _ _ _)
  refine Nat.le_trans ?_ (windowStatistics_length _ _ _)
  rw [List.length_map]; exact leftJoin_length_ge _ _ _ _

/-- No opportunity is dropped by the enrichment and statistics left joins:
every representative opportunity reaches DeliveryToPromiseData. -/
theorem no_opportunity_dropped (opps : List Opp) (deps : List Deposit) (owners : List OwnerRegion)
    (rels : List Relationship) (core : List CoreFinal) (ts : List TimeSeries) :
    ∀ o ∈ opps, ∃ out ∈ afterTypeLevel (addDepositsPromisedByType opps deps) owners rels core ts,
      out.row.tl.opp.opportunityId = o.opportunityId := by
  intro o ho
  obtain ⟨t, ht, rfl⟩ := (promised_keeps_opps opps deps).1 o ho
  obtain ⟨out, hout, h, _⟩ := afterTypeLevel_keeps _ owners rels core ts t ht
  exact ⟨out, hout, h⟩

/-! ## Early exits: no DeliveryToPromiseData, hence no report -/

theorem exit_missing_accounts (picks : Picks) (today : Date) (inp : Inputs) (h : inp.accountLevel = none) :
    runD2P picks today inp = .error (.exit "missing required dataset") := by
  simp [runD2P, h]; rfl

theorem exit_missing_any (picks : Picks) (today : Date) (inp : Inputs)
    (h : inp.accountLevel = none ∨ inp.aggregateBalances = none ∨ inp.relationships = none ∨
      inp.regions = none ∨ inp.users = none) :
    runD2P picks today inp = .error (.exit "missing required dataset") := by
  rcases h with h | h | h | h | h <;> simp [runD2P, h] <;> rfl

theorem exit_no_core (picks : Picks) (today : Date) (a : List (AccountRow String)) (b : List Balances)
    (r : List Relationship) (g : List Region) (u : List User) (h : coreLatest (coreReshaping b) = []) :
    runD2P picks today ⟨some a, some b, some r, some g, some u⟩ = .error (.exit "no positive core balances") := by
  simp [runD2P, h]; rfl

theorem exit_no_opportunities (picks : Picks) (today : Date) (a : List (AccountRow String)) (b : List Balances)
    (r : List Relationship) (g : List Region) (u : List User) (hc : coreLatest (coreReshaping b) ≠ [])
    (h : representative picks.opp ((filterAccountLevel today LOOKBACK_DAYS a).map selectOpp) = []) :
    runD2P picks today ⟨some a, some b, some r, some g, some u⟩ = .error (.exit "no remaining opportunities") := by
  have : ¬ (coreLatest (coreReshaping b)).length < 1 := by
    cases hh : coreLatest (coreReshaping b) with
    | nil => exact absurd hh hc
    | cons _ _ => simp
  simp [runD2P, h, this]; rfl

theorem exit_stale (picks : Picks) (today : Date) (a : List (AccountRow String)) (b : List Balances)
    (r : List Relationship) (g : List Region) (u : List User) (hc : coreLatest (coreReshaping b) ≠ [])
    (ho : representative picks.opp ((filterAccountLevel today LOOKBACK_DAYS a).map selectOpp) ≠ [])
    (aggMax relMax : Int)
    (hA : maxI ((coreLatest (coreReshaping b)).map (·.datePartition)) = some aggMax)
    (hR : maxI ((latestRelationships picks.relationship r).map (·.datePartition)) = some relMax)
    (hlt : aggMax < relMax) :
    runD2P picks today ⟨some a, some b, some r, some g, some u⟩ = .error (.exit "stale aggregates") := by
  have h1 : ¬ (coreLatest (coreReshaping b)).length < 1 := by
    cases hh : coreLatest (coreReshaping b) with
    | nil => exact absurd hh hc
    | cons _ _ => simp
  have h2 : ¬ (representative picks.opp ((filterAccountLevel today LOOKBACK_DAYS a).map selectOpp)).length < 1 := by
    cases hh : representative picks.opp ((filterAccountLevel today LOOKBACK_DAYS a).map selectOpp) with
    | nil => exact absurd hh ho
    | cons _ _ => simp
  simp [runD2P, h1, h2, hA, hR, staleGuard, hlt]; rfl

/-- Whenever the D2P job exits early, the report has no input and writes nothing. -/
theorem early_exit_no_report (picks : Picks) (today : Date) (inp : Inputs) (reason : String)
    (h : runD2P picks today inp = .error (.exit reason)) :
    reportingPath picks today inp = .error (.exit "missing required dataset") := by
  simp [reportingPath, h]; rfl

theorem report_missing (dtype : RaDtype) : runReport dtype none = .error (.exit "missing required dataset") := rfl
theorem report_empty (dtype : RaDtype) : runReport dtype (some []) = .error (.exit "empty report") := rfl

end D2P

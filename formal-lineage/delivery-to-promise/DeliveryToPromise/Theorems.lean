import DeliveryToPromise.Report

/-
Structural laws the identity claim rests on. None of these reasons about
floating-point values: floats only flow through as opaque column values or are
compared with the same Lean `Float` operations on both sides of an equation.
-/
namespace D2P

/-! ## Three-valued filters (`formal-lineage/function-equivalence.md`, F = G) -/

theorem isTrue_and3 (a b : Bool3) : isTrue (and3 a b) = (isTrue a && isTrue b) := by
  rcases a with _ | ⟨_ | _⟩ <;> rcases b with _ | ⟨_ | _⟩ <;> rfl

theorem and3_comm (a b : Bool3) : and3 a b = and3 b a := by
  rcases a with _ | ⟨_ | _⟩ <;> rcases b with _ | ⟨_ | _⟩ <;> rfl

/-- NULL is not TRUE: a NULL predicate drops the row, as FALSE does. -/
theorem filter3_null {α} (xs : List α) : filter3 (fun _ => none) xs = [] := by
  simp [filter3, isTrue]

/-- Sequential WHERE clauses equal one WHERE with SQL AND. -/
theorem filter3_filter3 {α} (p q : α → Bool3) (xs : List α) :
    filter3 p (filter3 q xs) = filter3 (fun x => and3 (p x) (q x)) xs := by
  simp only [filter3, List.filter_filter, isTrue_and3]

theorem filter3_congr {α} {p q : α → Bool3} (h : ∀ x, isTrue (p x) = isTrue (q x)) (xs : List α) :
    filter3 p xs = filter3 q xs := by
  simp only [filter3]; congr 1; funext x; exact h x

/-- A filter after a projection is the projection of a filter. -/
theorem filter3_map {α β} (p : β → Bool3) (f : α → β) (xs : List α) :
    filter3 p (xs.map f) = (filter3 (fun x => p (f x)) xs).map f := by
  simp only [filter3, List.filter_map]; rfl

theorem filter3_sublist {α} (p : α → Bool3) (xs : List α) : (filter3 p xs).length ≤ xs.length :=
  List.length_filter_le _ _

/-! ## SQL equi-join keys -/

/-- A NULL anywhere in a key never matches anything. -/
theorem joinKeyEq_null_left (k k' : Key) (h : none ∈ k) : joinKeyEq k k' = false := by
  induction k generalizing k' with
  | nil => simp at h
  | cons a as ih =>
    cases k' with
    | nil => cases a <;> rfl
    | cons b bs =>
      rcases List.mem_cons.mp h with h0 | h0
      · subst h0; rfl
      · cases a with
        | none => rfl
        | some a => cases b with
          | none => rfl
          | some b => simp [joinKeyEq, ih bs h0]

/-! ## Left join row preservation (pattern of RA-3674 `RowPreservation.lean`) -/

theorem optMatches_length_pos {β} (k : Key) (kr : β → Key) (r : List β) :
    1 ≤ (optMatches k kr r).length := by
  unfold optMatches
  cases hf : r.filter (fun b => joinKeyEq k (kr b)) with
  | nil => simp
  | cons m t => simp

theorem optMatches_length_one {β} (k : Key) (kr : β → Key) (r : List β)
    (h : (r.filter (fun b => joinKeyEq k (kr b))).length ≤ 1) : (optMatches k kr r).length = 1 := by
  unfold optMatches
  cases hf : r.filter (fun b => joinKeyEq k (kr b)) with
  | nil => rfl
  | cons m t =>
    rw [hf] at h
    simp only [List.length_cons] at h
    simp only [List.map_cons, List.length_cons, List.length_map]
    omega

/-- An unmatched left row gets a single NULL partner. -/
theorem optMatches_null_key {β} (k : Key) (kr : β → Key) (r : List β) (h : none ∈ k) :
    optMatches k kr r = [none] := by
  unfold optMatches
  rw [List.filter_eq_nil_iff.mpr (fun b _ => by simp [joinKeyEq_null_left k (kr b) h])]

theorem leftJoin_cons {α β} (kl : α → Key) (kr : β → Key) (a : α) (l : List α) (r : List β) :
    leftJoin kl kr (a :: l) r = (optMatches (kl a) kr r).map (fun b => (a, b)) ++ leftJoin kl kr l r := by
  simp [leftJoin]

/-- No left row is dropped. -/
theorem leftJoin_length_ge {α β} (kl : α → Key) (kr : β → Key) (l : List α) (r : List β) :
    l.length ≤ (leftJoin kl kr l r).length := by
  induction l with
  | nil => simp [leftJoin]
  | cons a l ih =>
    rw [leftJoin_cons, List.length_append, List.length_map]
    have := optMatches_length_pos (kl a) kr r
    simp only [List.length_cons]; omega

/-- Every left row occurs in the output, paired with a match or with NULL. -/
theorem leftJoin_mem {α β} (kl : α → Key) (kr : β → Key) (l : List α) (r : List β) (a : α) (h : a ∈ l) :
    ∃ b, (a, b) ∈ leftJoin kl kr l r := by
  induction l with
  | nil => simp at h
  | cons x l ih =>
    rw [leftJoin_cons]
    rcases List.mem_cons.mp h with rfl | h
    · cases hm : optMatches (kl a) kr r with
      | nil => have := optMatches_length_pos (kl a) kr r; rw [hm] at this; simp at this
      | cons b _ => exact ⟨b, by simp⟩
    · obtain ⟨b, hb⟩ := ih h
      exact ⟨b, List.mem_append_right _ hb⟩

/-- At most one right row per key: the join is row-for-row (exact count). -/
theorem leftJoin_length_eq {α β} (kl : α → Key) (kr : β → Key) (l : List α) (r : List β)
    (h : ∀ a ∈ l, (r.filter (fun b => joinKeyEq (kl a) (kr b))).length ≤ 1) :
    (leftJoin kl kr l r).length = l.length := by
  induction l with
  | nil => simp [leftJoin]
  | cons a l ih =>
    rw [leftJoin_cons, List.length_append, List.length_map,
      optMatches_length_one _ _ _ (h a (by simp)), ih (fun x hx => h x (by simp [hx]))]
    simp; omega

/-- With unique right keys the left side is returned exactly, in order. -/
theorem leftJoin_map_fst {α β} (kl : α → Key) (kr : β → Key) (l : List α) (r : List β)
    (h : ∀ a ∈ l, (r.filter (fun b => joinKeyEq (kl a) (kr b))).length ≤ 1) :
    (leftJoin kl kr l r).map Prod.fst = l := by
  induction l with
  | nil => simp [leftJoin]
  | cons a l ih =>
    rw [leftJoin_cons, List.map_append, ih (fun x hx => h x (by simp [hx]))]
    have h1 := optMatches_length_one (kl a) kr r (h a (by simp))
    cases hm : optMatches (kl a) kr r with
    | nil => rw [hm] at h1; simp at h1
    | cons b t =>
      rw [hm] at h1
      cases t with
      | nil => simp
      | cons _ _ => simp at h1

/-- Every output row carries one of the left rows (left side is never invented). -/
theorem leftJoin_fst_mem {α β} (kl : α → Key) (kr : β → Key) (l : List α) (r : List β) (p : α × Option β)
    (h : p ∈ leftJoin kl kr l r) : p.1 ∈ l := by
  simp only [leftJoin, List.mem_flatMap, List.mem_map] at h
  obtain ⟨a, ha, b, _, rfl⟩ := h
  exact ha

/-! ## Treasury normalization (`data.py:205-221`) -/

def RA_BUCKETS : List String := ["ZeroInterestDemand", "InterestBearingDemand", "TimedDeposit", "TreasuryHybrid"]

/-- The two treasury types land in the RA buckets. -/
theorem normalize_treasury_zero : normalizeType (some "TreasuryZeroInterestDemand") = some "ZeroInterestDemand" := rfl
theorem normalize_treasury_interest :
    normalizeType (some "TreasuryInterestBearingDemand") = some "InterestBearingDemand" := rfl

/-- Known RA buckets and the two treasury types map into the four buckets. -/
theorem normalize_into_buckets (t : String)
    (h : t ∈ RA_BUCKETS ∨ t = "TreasuryZeroInterestDemand" ∨ t = "TreasuryInterestBearingDemand") :
    ∃ b ∈ RA_BUCKETS, normalizeType (some t) = some b := by
  simp only [RA_BUCKETS, List.mem_cons, List.mem_nil_iff, or_false] at h
  rcases h with (rfl | rfl | rfl | rfl) | rfl | rfl <;> simp [normalizeType, RA_BUCKETS]

/-- Any other type, including unknown ones, passes through unchanged; no bucket is invented. -/
theorem normalize_passthrough (t : String)
    (h1 : t ≠ "TreasuryZeroInterestDemand") (h2 : t ≠ "TreasuryInterestBearingDemand") :
    normalizeType (some t) = some t := by
  unfold normalizeType; split <;> simp_all

theorem normalize_null : normalizeType none = none := rfl

theorem normalize_idempotent (t : Option String) : normalizeType (normalizeType t) = normalizeType t := by
  rcases t with _ | s
  · rfl
  · by_cases h1 : s = "TreasuryZeroInterestDemand"
    · subst h1; rfl
    · by_cases h2 : s = "TreasuryInterestBearingDemand"
      · subst h2; rfl
      · rw [normalize_passthrough s h1 h2, normalize_passthrough s h1 h2]

/-- Core reshaping emits only the four RA buckets (`data.py:307-315`). -/
theorem convertToLong_buckets (xs : List Balances) : ∀ c ∈ convertToLong xs, c.depositType ∈ RA_BUCKETS := by
  intro c hc
  simp only [convertToLong, List.mem_flatMap, List.mem_cons, List.mem_nil_iff, or_false] at hc
  obtain ⟨b, _, h⟩ := hc
  rcases h with rfl | rfl | rfl | rfl | rfl <;> simp [RA_BUCKETS]

/-- Conventional and treasury interest-bearing balances share one bucket. -/
theorem interest_bearing_shared (b : Balances) :
    ((convertToLong [b]).filter (·.depositType == "InterestBearingDemand")).map (·.balance) =
      [b.interestBearingDepositBalance, b.treasuryInterestBearingBalance] := by
  simp [convertToLong]

/-- Every balance row yields exactly five long rows before the positive filter. -/
theorem convertToLong_length (xs : List Balances) : (convertToLong xs).length = 5 * xs.length := by
  induction xs with
  | nil => rfl
  | cons b bs ih => simp [convertToLong, List.flatMap_cons] at *; omega

end D2P

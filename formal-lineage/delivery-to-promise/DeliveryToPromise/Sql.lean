/-
SQL value semantics shared by every stage.

Conventions (after RA-3674 `RowPreservation.lean`):
* A table is a `List`: a bag in which repeated rows count.
* `Option α` is a nullable column; `none` is SQL NULL.
* Predicates are three-valued (`Bool3 := Option Bool`); a filter keeps a row
  only when its predicate is TRUE, so NULL and FALSE both drop the row.
* Equi-join keys never match when any key component is NULL (`joinKeyEq`).
  Grouping and window partitioning put all NULL keys in one group (`==`).
* Floats use Lean `Float` (IEEE binary64, as Spark double). No theorem here
  treats them as real numbers.
-/
namespace D2P

/-! ## Three-valued logic -/

abbrev Bool3 := Option Bool

def and3 : Bool3 → Bool3 → Bool3
  | some false, _ => some false
  | _, some false => some false
  | some true, some true => some true
  | _, _ => none

def or3 : Bool3 → Bool3 → Bool3
  | some true, _ => some true
  | _, some true => some true
  | some false, some false => some false
  | _, _ => none

def not3 : Bool3 → Bool3 := Option.map not

/-- `WHERE p`: only TRUE keeps the row. -/
def isTrue : Bool3 → Bool
  | some true => true
  | _ => false

def filter3 {α} (p : α → Bool3) (xs : List α) : List α :=
  xs.filter (fun x => isTrue (p x))

/-- Nullable comparison: NULL on either side yields NULL. -/
def cmp3 {α} (r : α → α → Bool) : Option α → Option α → Bool3
  | some a, some b => some (r a b)
  | _, _ => none

def eq3 {α} [BEq α] : Option α → Option α → Bool3 := cmp3 (· == ·)
def ne3 {α} [BEq α] : Option α → Option α → Bool3 := cmp3 (fun a b => !(a == b))
def lt3 {α} [LT α] [DecidableRel (α := α) (· < ·)] : Option α → Option α → Bool3 :=
  cmp3 (fun a b => decide (a < b))
def le3 {α} [LE α] [DecidableRel (α := α) (· ≤ ·)] : Option α → Option α → Bool3 :=
  cmp3 (fun a b => decide (a ≤ b))

def gtZero (x : Option Float) : Bool3 := lt3 (some 0.0) x

/-! ## Keys -/

/-- Atomic key values. Floats are never used as keys in the modelled job. -/
inductive Atom where
  | s : String → Atom
  | i : Int → Atom
  deriving DecidableEq, Repr, Inhabited

abbrev Key := List (Option Atom)

/-- Equi-join key equality: every component non-null and equal. -/
def joinKeyEq : Key → Key → Bool
  | [], [] => true
  | some a :: as, some b :: bs => a == b && joinKeyEq as bs
  | _, _ => false

def kS (x : Option String) : Option Atom := x.map Atom.s
def kI (x : Option Int) : Option Atom := x.map Atom.i

/-! ## Aggregates (Spark: NULL inputs ignored; all-NULL or empty → NULL) -/

def sumF (xs : List (Option Float)) : Option Float :=
  match xs.filterMap id with
  | [] => none
  | y :: ys => some (ys.foldl (· + ·) y)

def maxBy {α} (lt : α → α → Bool) (xs : List (Option α)) : Option α :=
  match xs.filterMap id with
  | [] => none
  | y :: ys => some (ys.foldl (fun m z => if lt m z then z else m) y)

def minBy {α} (lt : α → α → Bool) (xs : List (Option α)) : Option α :=
  match xs.filterMap id with
  | [] => none
  | y :: ys => some (ys.foldl (fun m z => if lt z m then z else m) y)

def maxF := maxBy (fun (a b : Float) => decide (a < b))
def maxI := maxBy (fun (a b : Int) => decide (a < b))
def minI := minBy (fun (a b : Int) => decide (a < b))
def maxS := maxBy (fun (a b : String) => decide (a < b))

/-- Spark `a / b` on doubles with ANSI off: NULL operand or zero divisor → NULL. -/
def divF : Option Float → Option Float → Option Float
  | some a, some b => if b == 0.0 then none else some (a / b)
  | _, _ => none

def mulF : Option Float → Option Float → Option Float
  | some a, some b => some (a * b)
  | _, _ => none

/-! ## Generic bag operations -/

/-- Distinct values (each kept at its last occurrence). -/
def dedup {K} [BEq K] : List K → List K
  | [] => []
  | k :: ks => if ks.contains k then dedup ks else k :: dedup ks

/-- Distinct group keys. -/
def groupKeys {α K} [BEq K] (key : α → K) (xs : List α) : List K :=
  dedup (xs.map key)

/-- `groupBy`: NULL keys form one group (`==` on `Option`). -/
def groupBy {α K} [BEq K] (key : α → K) (xs : List α) : List (K × List α) :=
  (groupKeys key xs).map (fun k => (k, xs.filter (fun x => key x == k)))

def distinct {α} [BEq α] (xs : List α) : List α := dedup xs

/-- Right rows matching key `k`, or a single `none` when nothing matches. -/
def optMatches {β} (k : Key) (kr : β → Key) (r : List β) : List (Option β) :=
  match r.filter (fun b => joinKeyEq k (kr b)) with
  | [] => [none]
  | ms => ms.map some

/-- Left outer join with SQL key semantics; unmatched left rows pair with `none`. -/
def leftJoin {α β} (kl : α → Key) (kr : β → Key) (l : List α) (r : List β) :
    List (α × Option β) :=
  l.flatMap (fun a => (optMatches (kl a) kr r).map (fun b => (a, b)))

def innerJoin {α β} (kl : α → Key) (kr : β → Key) (l : List α) (r : List β) : List (α × β) :=
  l.flatMap (fun a => (r.filter (fun b => joinKeyEq (kl a) (kr b))).map (fun b => (a, b)))

/-- Left anti join with an arbitrary three-valued join condition. -/
def leftAnti {α β} (cond : α → β → Bool3) (l : List α) (r : List β) : List α :=
  l.filter (fun a => !(r.any (fun b => isTrue (cond a b))))

/--
`rank() over (partition by part order by ord desc) = 1`.
Spark orders DESC with NULLS LAST, so the rank-1 rows of a partition are those
equal to its largest non-null value, or every row if all are NULL.
-/
def rankTop {α K O} [BEq K] [BEq O] (best : List (Option O) → Option O)
    (part : α → K) (ord : α → Option O) (xs : List α) : List α :=
  xs.filter (fun x => ord x == best ((xs.filter (fun y => part y == part x)).map ord))

/-- The rank-1 tie set of each partition. -/
def topGroups {α K O} [BEq K] [BEq O] (best : List (Option O) → Option O)
    (part : α → K) (ord : α → Option O) (xs : List α) : List (List α) :=
  (groupBy part (rankTop best part ord xs)).map Prod.snd

/--
`row_number() over (...) = 1`. Spark keeps exactly one row of each rank-1 tie
set but does not specify which. `pick` makes that choice explicit; theorems
quantify over every `pick`, and the harness reports ties as ambiguous.
-/
def rowNumberTop {α K O} [BEq K] [BEq O] (pick : List α → Option α)
    (best : List (Option O) → Option O) (part : α → K) (ord : α → Option O)
    (xs : List α) : List α :=
  (topGroups best part ord xs).filterMap pick

/-- Default tie choice: first row in input order. -/
def firstPick {α} : List α → Option α := List.head?

/-- `explode`: NULL or empty array produces no rows. -/
def explode {α β} (arr : α → Option (List β)) (xs : List α) : List (α × β) :=
  xs.flatMap (fun x => ((arr x).getD []).map (fun b => (x, b)))

end D2P

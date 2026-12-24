# Delivery to Promise in Lean

This folder holds a Lean 4 model of the Delivery to Promise (DTP) reporting path and the proofs and checks behind its identity claim. The path runs from the five DeliveryToPromiseData inputs, through the Spark transform, to the 50-column DeliveryToPromise v2.2 report.

The model follows di-pipelines at `fd9d9b74b53946150a01ed68fb87e4ffa4b7bc1e`, mainly these two files:

- `ds-jobs/src/datascience_jobs/jobs/data/delivery_to_promise/delivery_to_promise_data.py`
- `ds-jobs/src/datascience_jobs/jobs/reports/delivery_to_promise/delivery_to_promise_report.py`

Each Lean stage cites the pinned file and the lines it models. The SHA256 prefixes in the file headers match the source receipt in `formal_lineage_2026_10_29/delivery-to-promise-sources.json`.

## Build and run

The project is pinned to Lean 4.19.0 (`lean-toolchain`) and uses only core Lean, with no Mathlib.

```bash
lake build
```

```bash
./.lake/build/bin/d2p-check
```

```bash
lake env lean AxiomsCheck.lean
```

`d2p-check` reads `synthetic/cases.json` and `synthetic/golden-report.json` straight from `src/workspaces/data_engineering/investigations/formal_lineage_2026_10_29/`. It writes `results/lean-results.json` and exits non-zero if any check fails. `results/axioms.txt` holds the `#print axioms` output.

## What "identity" means here

Identity has two parts:

1. **spec = pipeline (proved).** The model follows the source step by step: five WHERE clauses, a re-typing, a window WHERE, an extraction, a timed-deposit WHERE, a normalization, a stack, a positive WHERE and three chained left joins. A separate specification states each of those stages as a single query block. `runD2P_eq_spec` and `reportingPath_eq_spec` prove that the two programs are equal for every input, every run date and every row_number tie choice, including which early exit fires.
2. **model = real job (checked by examples).** On the 163 synthetic scenarios and the golden 50-column row, the Lean model reproduces every expected value recorded by the Databricks runs of the pinned PySpark/Pandas code. That is 164/164 checks, with no mismatches. Lean cannot execute Spark or Pandas, so this half is empirical evidence, not a proof.

## What is proved

The checked theorems depend only on `propext`, `Classical.choice` and `Quot.sound`. The repository contains no `sorry`, `admit`, `native_decide` or custom axiom.

| Claim | Theorems |
| --- | --- |
| Filter composition: sequential WHERE clauses equal one SQL AND under three-valued logic, and NULL drops a row like FALSE | `filter3_filter3`, `filter3_map`, `filter3_null`, `isTrue_and3`, `and3_comm` |
| The opportunity filter and history window equal one predicate | `filterAccountLevel_eq_spec` |
| Deposit extraction, timed deposits and normalization equal one SELECT … WHERE | `deposits_eq_spec`, `addDeposits_eq_spec` |
| Core reshaping equals one stack plus filter | `coreReshaping_eq_spec` |
| The three enrichment joins equal one nested comprehension | `enrich_eq_spec`, `afterTypeLevel_eq_spec` |
| The composed job and the report equal the specification | `runD2P_eq_spec`, `reportingPath_eq_spec` |
| SQL NULL join keys never match; an unmatched row gets one NULL partner | `joinKeyEq_null_left`, `optMatches_null_key` |
| A left join drops no left row and never invents one; with at most one right row per key it is exact and keeps order | `leftJoin_length_ge`, `leftJoin_mem`, `leftJoin_fst_mem`, `leftJoin_length_eq`, `leftJoin_map_fst` |
| No opportunity is dropped by the enrichment joins; with at most one owner, relationship and core row per key the row count is exact | `enrich_keeps_rows`, `enrich_length_ge`, `enrich_length_eq` |
| No opportunity is dropped from the promised-deposit join through the delivery-start and window-statistics joins to the output | `promised_keeps_opps`, `windowStatistics_back`, `afterTypeLevel_keeps`, `afterTypeLevel_length`, `no_opportunity_dropped` |
| The representative row keeps exactly one row per OpportunityId, and only input rows, for every lawful tie-breaking rule | `representative_exactly_one`, `rowNumberTop_unique`, `rowNumberTop_covers`, `rowNumberTop_sub`, `rankTop_covers` |
| Treasury normalization maps the two treasury types into the RA buckets, passes unknown and NULL types through unchanged, and is idempotent | `normalize_into_buckets`, `normalize_passthrough`, `normalize_null`, `normalize_idempotent` |
| The stack emits only the four buckets; conventional and treasury interest-bearing balances share one bucket | `convertToLong_buckets`, `interest_bearing_shared`, `convertToLong_length` |
| Each early exit produces no D2P output, and therefore no report: missing input, no positive core balance, no opportunity, stale aggregates, empty report input | `exit_missing_any`, `exit_no_core`, `exit_no_opportunities`, `exit_stale`, `early_exit_no_report`, `report_missing`, `report_empty` |

Some columns are doubles: sums, weighted averages, maxima and the `> 0` predicates. These are Lean `Float` (IEEE binary64) values that pass through the theorems as opaque values. Where a theorem relates two programs, both sides use the same `Float` operations. **No theorem treats a float as a real number**, so nothing here claims that an average is mathematically correct.

## What is checked by examples only

`d2p-check` builds each of the 163 cases exactly as the Databricks harness did (`synthetic/stages.py`, `stages_upstream.py`, `jobs.py`). It evaluates the Lean function and compares every expected key using `runner.py`'s rule. It then runs the full reporting path (D2P transform, then report) on the golden inputs and compares all 50 columns, their order and the row count with `golden-report.json`.

Result: **164/164 pass, with 0 mismatches** (`results/lean-results.json`). As a negative control, a copy of the expectations was altered: one value in each of the 27 suite stages and two golden cells. The harness then reported 136/164, with all 28 altered checks failing and 29 MISMATCH lines listed.

| Area | Suite stages (cases) |
| --- | --- |
| D2P transform | opportunity (24), window (21), promised (10), full_job (10), core_positive (4), ranking (3), account_extract (3), timeseries (3), core_aggregate (2), core_latest (1) |
| Report | report (6) |
| Downloader selection | versions (14), asof (6) |
| Writer and dispatch | writer (4), dispatch (7) |
| Upstream RA, snapshot, History, HQ, treasury | treasury (7), hq_delta (6), history_scenario (6), optional_branch (6), ra_dedup (4), hq_cap (3), history_account (3), history_empty (3), ra_distinct (3), snapshot_latest (2), snapshot_replace (1), hq_rerun (1) |

Where the Lean check differs from the Databricks check:

- **`promised`:** The Databricks fixture typed MaturityDate and PricingDate as strings, so they were compared lexically. The Lean harness parses them as dates, which is what the real job compares. The two orders agree for the ISO dates used here.
- **`ranking`:** The `row_number_tie` ambiguity flag comes from the model's own rank-1 tie set, not from the fixture markers.
- **`optional_branch`:** Like the Databricks check, this models only the `<dataset> is not None` predicate. The nested History transformation is not run.
- **`report_float_date` and `report_invalid_date`:** The model shows that Python `strptime` rejects the text. It does not reproduce Python's exact float `repr`.
- **`full_job` and the golden row:** The inputs are already selected, as in the Databricks run. The uploader cast and CSV round trip between DeliveryToPromiseData and the report are skipped, as the Databricks golden check also skipped them (it used `toPandas` with an Int64 cast). In the golden check, the `Last RA Run Date` value is likewise read as Int64.

## Out of scope or not modelled

- Downloader minor-version selection is modelled and checked as a separate function. It is **not** composed in front of `runD2P`, and the identity claim begins at the selected inputs.
- Dispatch is modelled only for its gates and write count. The effects on Latest and the historical `record.csv`, the CSV/ADLS persistence, Airflow scheduling and trigger rules, and path discovery are out of scope.
- Upstream RA computation and the full History, HQ and snapshot jobs are out of scope. Only the helper functions exercised by the suite are modelled, each on its own.
- The following Spark and Pandas edge cases are outside the model:
  - Python float `repr`.
  - Pandas format inference across mixed timestamp formats, and timezone-aware timestamps.
  - Spark `to_date` years that are not four digits.
  - Spark string-to-int casts with exponents. Under ANSI, fractional strings are treated as errors.
  - NaN group keys in the snapshot runner.
  - Summation order of doubles across partitions.
- Lean cannot execute PySpark or Pandas, so agreement with the real job is shown only on the synthetic suite. No production data was read and nothing was run on Databricks for this model.

## Modelling conventions

These follow RA-3674 `RowPreservation.lean`:

- Tables are `List`s treated as bags, so duplicates count.
- `Option` is SQL NULL. A filter keeps a row only when its three-valued predicate is TRUE.
- An equi-join key containing NULL never matches. Grouping and window partitioning treat all NULL keys as one group.
- `row_number()` takes an explicit tie choice (`Picks`). The theorems quantify over every lawful choice, and the harness uses the first row.
- Spark runs with the session timezone set to UTC and ANSI off, as the synthetic run did. The run date is 2026-10-29 and the clock 2026-10-29T05:00:00Z.
- A DESC sort puts NULLs last; an ASC sort (used by `lag`) puts NULLs first. Doubles are ordered with Spark's total order, where -0.0 = 0.0 and NaN is greatest.

## Files

| File | Contents |
| --- | --- |
| `DeliveryToPromise/Sql.lean` | Three-valued logic, keys, aggregates, joins, groupBy, rank and row_number |
| `DeliveryToPromise/Date.lean` | Civil dates, Spark `to_date`, `add_months`, `datediff`, formatting |
| `DeliveryToPromise/Stages.lean` | One function per transformation-table stage, with source line citations |
| `DeliveryToPromise/Pipeline.lean` | `runD2P`: stage composition and early exits as `Except Stop` |
| `DeliveryToPromise/Report.lean` | Pandas report: timestamp and date formatting, `strptime`, 50-column projection, `reportingPath` |
| `DeliveryToPromise/Selection.lean` | Spark and Pandas minor-version and as-of selection |
| `DeliveryToPromise/Upstream.lean` | Writer cast, dispatch, RA runner, snapshot runner, History helpers, treasury assumptions |
| `DeliveryToPromise/Theorems.lean` | Filter, join, key and normalization laws |
| `DeliveryToPromise/RowTheorems.lean` | Representative row, enrichment, statistics joins, early exits |
| `DeliveryToPromise/Spec.lean` | The single-block specification and `spec = pipeline` |
| `Main.lean` | `d2p-check` harness |
| `AxiomsCheck.lean` | `#print axioms` for the headline theorems |

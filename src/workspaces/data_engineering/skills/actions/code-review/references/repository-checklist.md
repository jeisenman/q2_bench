# Repository-specific code review checklist

Select groups from the changed behavior and repository. Each group has five
questions for one agent assignment. Record pass, finding, not applicable with
reason, or blocked with missing proof for each selected question. A checkbox
records completion of review, not an assertion that the answer is yes.

These questions combine the current review contract with inferences from
historical discussions. They are not findings against the current diff. Confirm
source behavior and the final reply context before reporting a defect. Historical
comments do not replace the target repository's current instructions or template.
See [history and limits](review-history.md) for collection and analysis coverage.

## Repository routing

All repository names below are under `precisionlender/`. Apply group A and L
to every review. Add other groups only when the changed component requires them.

| Repository | Additional groups and scope |
| --- | --- |
| di-pipelines | B–E for data jobs and DAGs; G/M/N/R for ingestion and views; I for deployment; K/O/Q for repair and replay; S for Redis diagnostics |
| di-schema-definitions | B/G/M/N for field contracts, generated schemas, and cross-store compatibility |
| di-scheduling | D, G, I for schedules, client resources, Contx configuration, Helm and deployment ownership |
| di-pyjobs | F for shared I/O, package compatibility, and bounded buffering; E for diagnostics/resources |
| di-pyadapters | F and H for adapter contracts, dependency pins, authentication and failure behavior |
| di-eventstreams | F/H/P for producer/consumer boundaries, auth, retries, readiness and schema delivery |
| di-model-server | F and H for fitting/serving runtime versions, serialization and routing |
| contx | G, H, I for metadata APIs, migrations, authentication, readiness and deployments |
| radar-notebooks, radar-libraries | B and J for financial meaning, predicates, nulls and settings |
| di-l3-cli | F for command inputs, output, error and dependency compatibility |
| di-adhoc-codeshare, di-research | J for scoped analysis and reproducible evidence; use current source rules |
| researcher | J only as a review baseline from the accepted spec and current public contracts; the collected PRs have no comments |

Sparse adapter, CLI, adhoc, and research comments do not establish independent
repository conventions. The routed questions for those repositories are review
inferences to verify against current source. Do not inspect protected Researcher
implementation trees. Use the published ingestion contracts where applicable.

## Historical source map

Use this map to route only the relevant five-question group. Regions name code
surfaces to inspect; they are not claims about current defects or exact paths.

| Group | Source repository and code region represented by comments |
| --- | --- |
| A | `di-pipelines`: accepted scope, PR files, artifact/revision evidence, ownership and reviewer decisions |
| B | `di-pipelines`, `di-schema-definitions`: source-to-field mapping, null handling, row grain, schemas/versions, persisted outputs |
| C | `di-pipelines`: historical reads, date partitions, backfill/replay arguments, cadence and snapshot refresh |
| D | `di-pipelines`, `di-scheduling`: DAG parse/runtime identity, client resources, task graph, delivery gates, skips and parser cost |
| E | `di-pipelines`, `di-pyjobs`: runner and I/O resource selection, measured usage, buffering/concurrency and diagnostics |
| F | `di-pyjobs`, `di-pyadapters`, `di-eventstreams`, `di-model-server`, `di-l3-cli`; one dependency comment is in `di-pipelines`: public I/O/API contracts, cleanup, packages/wheels, consumers and runtime/model compatibility |
| G | `contx`, `di-scheduling`, `di-pipelines`: metadata generation/API payloads, client resources, schemas, cross-store delivery and rollout order |
| H | `di-eventstreams`, `contx`, `di-model-server`: auth/subscriber health, migrations/routes/readiness, and model artifact store/load/route/predict |
| I | `contx`, `di-scheduling`, `di-pipelines`: pipeline/Helm approval and dry-run paths, rollout health/state, deployment ownership and image tags |
| J | `radar-notebooks`, `radar-libraries`, `di-pipelines`: financial predicates/calculations and tests, plus comparison reports/assertions; `researcher` and adhoc repos have baseline inference only |
| K | `di-pipelines`: one-time repair entrypoint, target/state checks, preview/write boundary, bounded cleanup and readback |
| L | `di-model-server`, `di-pipelines`: test condition and CI collection, result publication, field population and downstream persisted evidence |
| M | `di-pipelines`, `di-schema-definitions`: nested schema evolution, repeated arrays, snapshot keys, generated SQL/types and enum mapping |
| N | `di-pipelines`, `di-schema-definitions`: tenant storage/table paths, consumer views, sanitization, access filters and table helpers |
| O | `di-pipelines`: storage listing/deletion and path parsing, database table/view cleanup, deactivation order and temporary backfill settings |
| P | `di-eventstreams`: topic/subscriber topology, schema delivery/recovery, auth selection, startup connectivity and producer/consumer interfaces |
| Q | `di-pipelines`: runtime date/client chunks, rendered task arguments, chunk dependencies, export/copy scope and orchestration payload |
| R | `di-pipelines`: generated SQL, runner lifecycle/connection factories, header readers/casts, isolated target selection and deterministic schema/file choice |
| S | `di-pipelines`: Redis scan/TTL/delete diagnostics, connection deadlines/TLS, partial probe results and per-key retry/I/O behavior |

The source links under each group identify the cited PRs and comments. Bot
comments, author reports and inferred routes remain leads. Confirm them in the
target repository's current source, tests, instructions and final PR replies.

## Field-change verification gate

For every added or changed data field, run both the applicable structural
lineage check and the applicable formal verifier for the changed transformation.
Pin the reviewed source revisions and scope. Record results in the review
ledger. If either verifier cannot cover the field, mapping, or affected path,
record it as `blocked` with the missing proof; do not treat an unsupported or
unknown result as a pass. Structural lineage checks compatibility contracts;
formal comparison covers only its declared executable profile. Neither alone
proves runtime data equivalence.

Use [local lineage checks](../../../../../../../docs/lineage.md) for manifest build,
comparison and PR coverage. Use the [formal lineage guide](../../../../../../../formal-lineage/README.md)
and its project-specific command for the affected transformation. For DI
Pipelines, the [boundary comparison workflow](../../../../../../../formal-lineage/di-pipelines/pipeline-boundary-tests.md)
describes source-pinned before/after inputs and Databricks execution.

## A. Accepted behavior and scope

- [ ] A1. Does each accepted criterion map to changed code and a current result, with failed or missing evidence stated?
- [ ] A2. Do the base/head commits, deployed artifact, dependencies and test evidence describe the same change?
- [ ] A3. Are changes confined to the agreed components, with accidental files removed and required spec synchronization/archiving complete?
- [ ] A4. Are package ownership and cross-repository prerequisites current, with an explicit delivery order for separately owned work?
- [ ] A5. Were reviewer replies and later decisions checked before turning a suggestion, bot warning or style preference into a blocker?

Sources: [artifact mismatch](https://github.com/precisionlender/di-pipelines/pull/3002#discussion_r4446610678),
[accidental submodule](https://github.com/precisionlender/di-pipelines/pull/2660#issuecomment-3224656593),
[split-ticket acknowledgment](https://github.com/precisionlender/di-pipelines/pull/2908#issuecomment-4857792519),
[withdrawn configuration concern](https://github.com/precisionlender/di-pipelines/pull/2844#discussion_r3220968657).
A1 also comes from the accepted SDLC role contract.

## B. Data meaning and schema compatibility

- [ ] B1. Does each requested field map to the authoritative source property, with exact spelling, case, type, units and business meaning?
- [ ] B2. Are null, absent, empty and zero values handled according to the source and output contracts, including older inputs?
- [ ] B3. Are row grain, join keys, uniqueness, parent/child handling and aggregation totals preserved for changed and unchanged rows?
- [ ] B4. Are metadata order, transform selection, dataset versions, DAG pins, copy versions and external schemas aligned?
- [ ] B5. Do populated values reach the persisted report or consumer, rather than only appearing in a declared schema or intermediate output?

Sources: [wrong financial field](https://github.com/precisionlender/di-pipelines/pull/2689#discussion_r2376201374),
[optional strings](https://github.com/precisionlender/di-pipelines/pull/2746#discussion_r2550454324),
[aggregation comparison report](https://github.com/precisionlender/di-pipelines/pull/2982#issuecomment-5914454948),
[column order and version](https://github.com/precisionlender/di-pipelines/pull/2892#discussion_r3471360208),
[all-null evidence gap](https://github.com/precisionlender/di-pipelines/pull/2689#issuecomment-3308247278).
The aggregation report is an author claim to reproduce, not independent proof.
Ordering is a compatibility check only where the published format is positional.
Do not require physical Snowflake ordinal order when consumers do not use it:
[withdrawn ordinal fix](https://github.com/precisionlender/di-pipelines/pull/2644#issuecomment-3100415576).

## C. Historical dates, state and replay

- [ ] C1. Are run date, data date, write partition, time zone and inclusive/exclusive boundaries defined and tested at their edges?
- [ ] C2. Can prior source versions omit newly optional fields without breaking historical reads or backfills?
- [ ] C3. Does replay use arguments the job actually supports and cover the required clients, dates, version partitions and downstream consumers?
- [ ] C4. Does replay preserve normal daily/weekly/monthly cadence, exclude unaffected work and bound the agreed workload?
- [ ] C5. For incremental or corrective processing, are prior state and source timestamps pinned so later corrections and reruns do not change the intended result?

Sources: [historical missing columns, bot candidate](https://github.com/precisionlender/di-pipelines/pull/3002#discussion_r4443776484),
[unsupported backfill flag](https://github.com/precisionlender/di-pipelines/pull/2928#discussion_r3806215224),
[cadence correction](https://github.com/precisionlender/di-pipelines/pull/2928#discussion_r3908437023),
[incremental provenance, bot candidate](https://github.com/precisionlender/di-pipelines/pull/3037#discussion_r4486373811).
Use current lineage and replay contracts; a scoped lineage report is not proof
of whole-repository coverage or runtime data equivalence.
Check snapshot refresh independently from history backfill; a job's backfill
flag may not rebuild the snapshot selected by downstream readers:
[snapshot refresh contract](https://github.com/precisionlender/di-pipelines/pull/2454#discussion_r1913409053).

## D. DAG construction and runtime routing

- [ ] D1. Is parse-time configuration separated from runtime client identity, without loop-variable leakage between clients?
- [ ] D2. Do tenant, environment, region, resource group, delivery eligibility and storage paths use the correct runtime resources and current path helpers such as ActivityContextPath?
- [ ] D3. Do task changes preserve required dependencies, copy tasks and expected graph membership at the affected graph scope?
- [ ] D4. Are trigger rules, retries, skips and no-data results compatible with the actual operator and downstream completion gates?
- [ ] D5. Do manual parameters, defaults, task groups and concurrency controls implement the intended scope without excessive parser work?

Sources: [runtime identity](https://github.com/precisionlender/di-pipelines/pull/2687#discussion_r2355987145),
[last-client configuration](https://github.com/precisionlender/di-pipelines/pull/2687#discussion_r2369738792),
[missing delivery gate](https://github.com/precisionlender/di-pipelines/pull/2927#discussion_r3797736810),
[retained graph tasks](https://github.com/precisionlender/di-pipelines/pull/2928#discussion_r3848647723),
[skip compatibility, bot candidate](https://github.com/precisionlender/di-pipelines/pull/3038#discussion_r4517455259),
[parser cost](https://github.com/precisionlender/di-pipelines/pull/2928#discussion_r3848623285).

## E. Compute, resources and diagnostic behavior

- [ ] E1. Is Batch/Spark/KPO appropriate for the workload, and does the changed resource, timeout or retry setting reach the actual runner and failing I/O operation?
- [ ] E2. Are client overrides and defaults preserved, with one affected and one unaffected configuration checked where selection changes?
- [ ] E3. Are configured resources distinguished from observed usage, with inputs and execution scope stated for sizing evidence?
- [ ] E4. Are buffering, partitioning and outbound concurrency bounded according to the contract, without silently reducing requested limits?
- [ ] E5. Do diagnostics survive the relevant failure/restart paths without leaking credentials, changing normal results or making optional instrumentation fatal?

Sources: [wrong I/O client](https://github.com/precisionlender/di-pipelines/pull/3019#discussion_r4401269031),
[wrong runner setting](https://github.com/precisionlender/di-pipelines/pull/3019#discussion_r4401571001),
[effective resource evidence](https://github.com/precisionlender/di-pipelines/pull/2791#issuecomment-4076391438),
[allocation versus usage](https://github.com/precisionlender/di-pipelines/pull/2794#discussion_r2949060281),
[oversized chunks, bot candidate](https://github.com/precisionlender/di-pyjobs/pull/260#discussion_r4519013267),
[optional instrumentation, bot candidate](https://github.com/precisionlender/di-pyjobs/pull/257#discussion_r4446234481).
The requested-limit constraint comes from current qtwo_bench instructions when
reviewing that repository; verify the target's own concurrency contract elsewhere.

## F. Shared libraries, I/O and dependency changes

- [ ] F1. Do public interfaces preserve caller expectations for input types, return values, streaming, seek/read behavior and supported modes?
- [ ] F2. Are errors, cleanup and context-manager exits tested with realistic failure behavior rather than permissive mocks?
- [ ] F3. Do manifests, lockfiles, indexes, built-wheel contents, package versions and deployment images resolve the tested artifact reproducibly?
- [ ] F4. Do tests use the new SDK or adapter on the actual changed path and include relevant existing consumers?
- [ ] F5. Are supported runtime versions and model serialization/routing versions compatible through rollout and rollback?

Sources: [parser interface, bot candidate](https://github.com/precisionlender/di-pyjobs/pull/258#discussion_r4473499554),
[mock suppresses exceptions, bot candidate](https://github.com/precisionlender/di-pyjobs/pull/258#discussion_r4516195651),
[dependency declaration](https://github.com/precisionlender/di-pipelines/pull/2715#discussion_r2491445898),
[legacy fixture, bot candidate](https://github.com/precisionlender/di-pyjobs/pull/261#discussion_r4527634826),
[model rollout report](https://github.com/precisionlender/di-model-server/pull/163#issuecomment-5890465809).
Require only documented supported modes; do not infer ZIP or other format support
from a hypothetical bot concern.
Inspect the built artifact rather than source imports alone:
[missing package in a wheel, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2797#discussion_r2966914305).
For optional companion files, check main-only, companion-only if supported,
both-present and both-absent paths, with the SDK's actual missing-path exception:
[combined-read regression, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2802#discussion_r2977710209).

## G. Metadata, views and cross-store delivery

- [ ] G1. Do schema definitions, generated metadata and ingestion payloads agree on field names, types, wrappers and required parameters?
- [ ] G2. Are client/product associations, identifiers and uniqueness preserved when metadata records are updated or generated?
- [ ] G3. Do Databricks/Snowflake/report changes and deployment order preserve the published dataset contract?
- [ ] G4. Are actual client database, role, region and resource references verified, including access isolation for shared views?
- [ ] G5. Are scheduling, copy tasks, metadata changelog and required follow-on changes complete or explicitly tracked as dependencies?

Sources: [GraphQL variables, bot candidate](https://github.com/precisionlender/contx/pull/193#discussion_r4497384505),
[preserve product associations, bot candidate](https://github.com/precisionlender/contx/pull/195#discussion_r4515603073),
[external schema coordination](https://github.com/precisionlender/di-pipelines/pull/2689#issuecomment-3293502994),
[client database and region](https://github.com/precisionlender/di-scheduling/pull/815#discussion_r3668844296),
[repository template example](https://github.com/precisionlender/di-pipelines/pull/2660).
Load the current template; unchecked historical boxes are not completed work.

## H. Service integration, models and framework upgrades

- [ ] H1. Does validation exercise the deployed authentication method and required permissions, with credentials kept out of output?
- [ ] H2. Do readiness and health checks test the service capability consumers need, rather than only process existence?
- [ ] H3. Do integration tests cover real API or subscriber boundaries separately from isolated unit doubles?
- [ ] H4. For framework/schema upgrades, do fresh installation and existing migration paths work, including historical imports and user-facing routes?
- [ ] H5. For model changes, do store, load, route and predict work with supported old and new artifacts and the intended rollout order?

Sources: [deployed auth path](https://github.com/precisionlender/di-eventstreams/pull/26#issuecomment-4195267350),
[subscriber readiness](https://github.com/precisionlender/di-eventstreams/pull/38#discussion_r3196546083),
[migration request](https://github.com/precisionlender/contx/pull/193#issuecomment-5825088587),
[logout behavior, bot candidate](https://github.com/precisionlender/contx/pull/196#discussion_r4517090147),
[model package version](https://github.com/precisionlender/di-model-server/pull/164#discussion_r4272730165).
For cross-client training, verify eligible client groups and exclusion of test/DV
data; this is distinct from per-client delivery selection:
[production-group author explanation](https://github.com/precisionlender/di-pipelines/pull/2843#discussion_r3235605710).

## I. Deployment and infrastructure changes

- [ ] I1. Are approval dependencies effective for every mutating job, including independent jobs and alternate paths?
- [ ] I2. Do preview/dry-run paths avoid mutation and show the intended target and change before apply?
- [ ] I3. Does rollout wait for the required health state, with failures and component status reported accurately?
- [ ] I4. Are persisted data, recovery state and failure reports preserved through replacement, restart and retry?
- [ ] I5. Are deployed source revision, image/configuration, build and no-build tag paths, ownership and rollback verified for the affected environment?

Sources: [approval bypass, bot candidate](https://github.com/precisionlender/contx/pull/193#discussion_r4298095082),
[mutating dry run, bot candidate](https://github.com/precisionlender/contx/pull/195#discussion_r4515602982),
[rollout health, bot candidate](https://github.com/precisionlender/contx/pull/197#discussion_r4517334447),
[state loss on replacement, bot candidate](https://github.com/precisionlender/di-scheduling/pull/826#discussion_r4456582800),
[deployment ownership](https://github.com/precisionlender/di-scheduling/pull/825#discussion_r4401224574).
These are questions to validate against current code, not accepted historical
defects. Deployment and production execution follow their own authorized scope.
For skipped builds, verify that the deployment still names a published image:
[unpublished no-build tag, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2818#discussion_r3040150037).

## J. Analysis, financial predicates and research outputs

- [ ] J1. Are inputs, source versions, client/date window and relevant assumptions stated so the result can be reproduced?
- [ ] J2. Do predicates and financial calculations cover truth tables, boundary dates, nulls, incomplete settings and relevant parent/child cases?
- [ ] J3. Do comparisons check intended values, grain, schema and unchanged cases, and cause validation to fail on a real mismatch?
- [ ] J4. Are expected results derived from accepted business behavior rather than changed only to silence a failing test?
- [ ] J5. Are limitations, unexecuted checks and external evidence distinguished from verified conclusions, with source ownership respected?

Sources: [predicate truth table](https://github.com/precisionlender/radar-notebooks/pull/2228#discussion_r4471000859),
[preserve expected behavior](https://github.com/precisionlender/radar-libraries/pull/655#discussion_r4484768053),
[comparison must fail, bot candidate](https://github.com/precisionlender/di-pipelines/pull/3037#discussion_r4494573724),
[reported comparison scope](https://github.com/precisionlender/di-pipelines/pull/2982#issuecomment-5914454948).
For sparse research/adhoc history, these are baseline review inferences, not
independently established repository conventions.

## K. One-time repair and cleanup behavior

- [ ] K1. Does the repair verify current state and exact target identity before using a historical incident as its reason to write?
- [ ] K2. Does preview default safely, and are write authorization and the required maintenance conditions explicit?
- [ ] K3. Do exact existing results produce a no-op while conflicting or partial state stops with an actionable error?
- [ ] K4. Are writes and cleanup bounded to the intended tenant, partition and records, with partial-failure recovery and readback defined?
- [ ] K5. Do regression checks and deployment evidence cover preview, rejection, write, readback and repeat execution as required by the spec?

Source: [repair review summary, bot candidate](https://github.com/precisionlender/di-pipelines/pull/3050#pullrequestreview-6122132682).
This is an inferred review group from the repair's stated contract and an
unverified bot summary. The PR records pending cloud validation; this source
does not prove successful deployment or authorize production writes.

## L. Regression proof and final review result

- [ ] L1. Do tests reach the changed behavior and fail for the intended defect, with success, boundary and failure cases relevant to the contract?
- [ ] L2. Are the affected tests actually collected by CI, and are their results published and associated with the reviewed revision?
- [ ] L3. Does integration evidence identify environment, qualifying data, expected/actual results and the persisted downstream output?
- [ ] L4. Are affected checks rerun after fixes, with remaining failures, exclusions and unavailable evidence retained in the report?
- [ ] L5. Does each finding have a current file/line, severity, triggering condition, expected/actual behavior and evidence, without unsupported claims of approval or completion?

Sources: [test fails on wrong condition, bot candidate](https://github.com/precisionlender/di-model-server/pull/164#discussion_r4298123300),
[tests outside CI collection, bot candidate](https://github.com/precisionlender/di-pipelines/pull/3002#discussion_r4443776550),
[unpublished results, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2956#discussion_r3882947668),
[green execution with missing values](https://github.com/precisionlender/di-pipelines/pull/2951#issuecomment-5511904804).
L4 and L5 also come from the accepted SDLC review contract.

## M. Nested data and generated SQL

- [ ] M1. Do unions and schema evolution handle changes inside arrays and structs across supported old and new versions?
- [ ] M2. Do repeated-field extraction and paired arrays preserve element correspondence, cardinality and null/empty semantics?
- [ ] M3. Are snapshot identity, partition keys and merge/deduplication keys consistent with metadata and real multi-row cases?
- [ ] M4. Do generated SQL and version paths include existing fields and preserve required numeric precision and nullability?
- [ ] M5. Are raw-to-derived renames, enum additions and unknown values handled according to the accepted mapping contract?

Sources: [nested union failure](https://github.com/precisionlender/di-pipelines/pull/2624#pullrequestreview-2951420133),
[array alignment](https://github.com/precisionlender/di-pipelines/pull/2562#discussion_r2216837395),
[snapshot keys](https://github.com/precisionlender/di-pipelines/pull/2764#discussion_r2770197727),
[numeric mapping](https://github.com/precisionlender/di-pipelines/pull/2771#discussion_r2765586740),
[unknown-enum decision](https://github.com/precisionlender/di-pipelines/pull/2935#discussion_r3692153210).
The historical numeric precision was uncertain. Verify the current contract.

## N. Tenant isolation and consumer views

- [ ] N1. Are isolated and shared tenant paths both covered, including table creation and client eligibility?
- [ ] N2. Do combined views preserve isolated storage and enforce the intended account, role and client visibility filters?
- [ ] N3. Does every exposed view preserve the current field sanitization policy, including added columns?
- [ ] N4. Do direct consumer-view queries compile and return the expected populated values in required environments?
- [ ] N5. Are fully qualified/staging table helpers used within their owning package without violating cross-package boundaries?

Sources: [tenant-path coverage](https://github.com/precisionlender/di-pipelines/pull/2751#discussion_r2582631110),
[isolation explanation](https://github.com/precisionlender/di-pipelines/pull/2789#discussion_r2932881759),
[access-filter author explanation](https://github.com/precisionlender/di-pipelines/pull/2789#discussion_r2932840806),
[missed sanitization view](https://github.com/precisionlender/di-schema-definitions/pull/128#discussion_r2560481050),
[consumer queries](https://github.com/precisionlender/di-pipelines/pull/2771#issuecomment-3854354151),
[table helper](https://github.com/precisionlender/di-pipelines/pull/2625#discussion_r2167349604).
Author explanations require verification against current SQL and access behavior.

## O. Storage cleanup and temporary backfill configuration

- [ ] O1. Are listing and deletion constrained to the intended client, date and major version before storage traversal?
- [ ] O2. Do path parsing and cleanup tests prove unrelated dates/major versions remain while intended lower minor versions are removed?
- [ ] O3. Do database deletion paths distinguish tables from views, propagate failures and close cursors?
- [ ] O4. Are deletion prerequisites and client status verified across authoritative sources, with access preserved until authorized cleanup completes?
- [ ] O5. Are one-time backfill flags and resource increases removed or reverted after verified completion, with normal scheduling restored?

Sources: [bounded traversal](https://github.com/precisionlender/di-pipelines/pull/2470#discussion_r1970398195),
[path parsing defect](https://github.com/precisionlender/di-pipelines/pull/2535#discussion_r2031555912),
[reproduce cleanup](https://github.com/precisionlender/di-pipelines/pull/2535#issuecomment-2783851849),
[table/view deletion](https://github.com/precisionlender/di-pipelines/pull/2538#discussion_r2029345151),
[deactivation order](https://github.com/precisionlender/di-pipelines/pull/2759#issuecomment-3671969493),
[backfill reversal](https://github.com/precisionlender/di-pipelines/pull/2701#issuecomment-3362983166).
Historical client status does not authorize a new deletion.

## P. Event delivery and authentication modes

- [ ] P1. Does subscriber/topic/event-handler topology match the current delivery contract without duplicate or missing subscriptions?
- [ ] P2. Are schema version changes and delivery failures handled visibly under the final accepted upgrade and recovery policy?
- [ ] P3. Do local and deployed authentication modes select real credentials, with empty examples and safe defaults rather than active placeholder tokens?
- [ ] P4. Do integration and startup checks exercise every configured channel and claimed auth mode without silently requiring another mode's configuration?
- [ ] P5. Are public API compatibility, existing consumers and changed interface boundaries verified before accepting a breaking simplification?

Sources: [topic topology](https://github.com/precisionlender/di-eventstreams/pull/6#discussion_r2933672411),
[major-version delivery question](https://github.com/precisionlender/di-eventstreams/pull/48#issuecomment-4792656525),
[active placeholder, bot candidate](https://github.com/precisionlender/di-eventstreams/pull/10#discussion_r2984415639),
[auth-mode harness, bot candidate](https://github.com/precisionlender/di-eventstreams/pull/10#discussion_r2984415742),
[consumer-scope author reply](https://github.com/precisionlender/di-eventstreams/pull/10#discussion_r3018012401).
Recovery location is a design decision. Earlier dead-letter and blocking-retry
comments in one PR were superseded by external recovery; do not combine them:
[revised recovery scope](https://github.com/precisionlender/di-eventstreams/pull/46#issuecomment-4615987055).
Check every configured channel:
[startup connectivity, bot candidate](https://github.com/precisionlender/di-eventstreams/pull/46#discussion_r3351716835).

## Q. Runtime date chunks and copy scope

- [ ] Q1. Do runtime client/date parameters, rather than parse-time defaults, determine the generated work and rendered job arguments?
- [ ] Q2. Do short and multi-chunk ranges cover the requested window exactly, with unique tasks, no gaps/overlap and correct end clipping?
- [ ] Q3. Do downstream tasks wait for every required chunk rather than only the last loop-created task group?
- [ ] Q4. Are new templates rendered and helper signatures checked on populated runtime paths, with isolated per-loop configuration?
- [ ] Q5. Does export/copy scope match the real storage layout, including missing DatePartitions, multiple dates and bounded orchestration metadata?

Sources: [runtime-date issue, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2885#discussion_r3374522904),
[runtime configuration clarification](https://github.com/precisionlender/di-pipelines/pull/2885#discussion_r3374806827),
[repeated ranges, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2885#discussion_r3350864751),
[last-group dependency, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2885#discussion_r3350864712),
[template rendering, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2885#discussion_r3325775342),
[copy without date folders](https://github.com/precisionlender/di-pipelines/pull/2544#discussion_r2078054796),
[orchestration payload limit](https://github.com/precisionlender/di-pipelines/pull/2494#discussion_r1981671270).

## R. Ingestion and runner refactors

- [ ] R1. Do old/new generated SQL source expressions, aliases and predicates match, including legacy per-table acronym and digit naming exceptions?
- [ ] R2. Do overridden lifecycle methods preserve required superclass setup, initialized properties and the actual connection-factory interface?
- [ ] R3. Do header-driven readers test shuffled, missing and extra columns plus actual string-to-type casts and invalid values?
- [ ] R4. Does isolated-client target selection fail when required schema/stage configuration is absent, without loading a default shared target?
- [ ] R5. Are schema and file selection deterministic for equal versions, later same-version corrections, null-bearing duplicates and missing optional metadata?

Sources: [generated SQL comparison](https://github.com/precisionlender/di-pipelines/pull/2585#discussion_r2138612686),
[legacy naming exception](https://github.com/precisionlender/di-pipelines/pull/2585#discussion_r2141202900),
[lost base setup](https://github.com/precisionlender/di-pipelines/pull/2585#discussion_r2109957112),
[cast coverage, bot candidate](https://github.com/precisionlender/di-pipelines/pull/2876#discussion_r3271065593),
[required isolated schema](https://github.com/precisionlender/di-pipelines/pull/2585#discussion_r2138626334),
[same-version correction](https://github.com/precisionlender/di-pipelines/pull/2916#issuecomment-4928423909),
[optional metadata fallback](https://github.com/precisionlender/di-pipelines/pull/2929#discussion_r3632460502).
Missing target configuration and missing optional tie-break metadata have
different consequences; validate the failure/fallback rule for each boundary.

## S. Redis diagnostics and broker cleanup

- [ ] S1. Are key scans nonblocking and bounded so optional diagnostics cannot stall the live broker?
- [ ] S2. Are TTL or deletion changes limited to explicitly eligible keys, preserving live queues and control state?
- [ ] S3. Are connection/read deadlines and TLS selection correct for the configured endpoint?
- [ ] S4. Does one unsupported or failed probe preserve useful successful results without exposing raw sensitive commands or client details?
- [ ] S5. Are per-key I/O, empty-result behavior and existing retry policy tested without adding unrelated resilience changes?

Sources, all bot candidates requiring current-source checks:
[blocking scan](https://github.com/precisionlender/di-pipelines/pull/2834#discussion_r3149692490),
[expiry scope](https://github.com/precisionlender/di-pipelines/pull/2834#discussion_r3150153710),
[deadline bounds](https://github.com/precisionlender/di-pipelines/pull/2834#discussion_r3149693859),
[TLS selection](https://github.com/precisionlender/di-pipelines/pull/2834#discussion_r3149738484),
[partial results](https://github.com/precisionlender/di-pipelines/pull/2834#discussion_r3149733821),
[sensitive content](https://github.com/precisionlender/di-pipelines/pull/2834#discussion_r3150153740),
[unrelated retry change](https://github.com/precisionlender/di-pipelines/pull/2834#discussion_r3150153651).

---
name: sdlc-discovery
type: workflow
description: Define a problem, map possible causes, and retain an evidence-backed research plan for specification.
when_to_invoke: During SDLC discovery and while grilling unresolved facts.
---

# Discovery

Define the problem before selecting a cause or solution. Build a cause map,
collect bounded evidence that separates competing explanations, and retain
reproducible findings for Grill with Docs and spec review. Discovery does not
authorize implementation, remediation, or deployment.

## Establish the problem and scope

Read the chat request, Jira ticket and linked requirements when applicable,
repository instructions, relevant code and tests, and prior investigation notes.
Use available evidence to draft:

- Expected and observed behavior, impact, affected users and environments.
- The intended change and a measurable outcome. Use a numeric target when the
  request supports one; otherwise define an observable pass/fail condition.
  Mark a proposed target as unconfirmed instead of inventing an accepted value.
- Component parts, dependencies, affected consumers, and scope exclusions.
- Required resources, connections, evidence gaps, and a stop condition.
- Proposed before/after checks and regression checks. These are plans until run.

Separate facts, user decisions, and agent proposals. A feature request may have
no failure symptom; investigate contract and design uncertainties in that case.
Do not invent a root cause to fill the template.

Resolve facts through scoped reads before asking the user. Ask one focused
question at a time when intent, constraints, or access cannot be established.
If evidence challenges the original objective, retain the conflict and ask for
a scope decision. Do not silently replace the objective.

A single discovery pass can proceed within the request. Before any repeated
agent, implementation, review, or retry loop, confirm with the user the numeric
objective and measurement, changed behavior, components and dependencies, and
required connections. Record limits and stop conditions. Skill availability
alone is not a request to start a loop.

When delegation is available, use Sol 6.1 for problem framing, causal reasoning,
and comparison of repository patterns. Use Luna for bounded log extraction,
source searches, and read-only searches of relevant Slack, Teams, or Outlook
content. Give each task a question, scope, output contract, and stop condition;
retain its source evidence and assess its conclusions. Delegate screen control
to Terra 6.1. Resolve available models before delegation; report an unavailable
required model. Do not send messages to others as part of evidence collection.

## Retain the research plan

Use `src/workspaces/data_engineering/investigations/<ticket-or-topic>/`.
Maintain `research-plan.md`; use descriptive question labels rather than
internal execution identifiers. Resume an existing plan instead of overwriting
prior findings. Add an `AGENTS.md` describing the investigation's architecture,
dependencies, and workflow. Keep reproducible query and notebook source nearby;
keep raw production payloads, credentials, and generated results out of Git.

## Connections

Before a remote read, record each required connection in `research-plan.md`.
Choose it because it can answer a named question. Local evidence may be enough;
in that case, record that no remote connection is needed and explain why.

| Resource and target | Why connect | Access needed | Status and evidence | Next step |
| --- | --- | --- | --- | --- |
| Service/repository, environment, client, region, or workspace | Question and observation this source can provide | Read capability and owning skill/tool; never credentials | Not checked, connected for the named capability, blocked, or not needed; dated evidence link | Smallest read, access gap, or reason to stop |

Use the source routing table below to select connections. Record why a connection
is needed, not just its name. For example, Resource Discovery resolves client and
datastore identity; Airflow provides task state and timing; Databricks can check
field propagation. These sources answer different questions. An authenticated
session does not prove access to a dataset or permission to execute compute.
Use `check` only for required targets, then record the capability actually
verified. Never place credentials or secret-bearing URLs in the plan.

Ping each of the resources that we need access to and validate that connection works. If not, triage connections and 
suggest improvement to connection.

## Locate adequate test data

Before handing a data-engineering change to grilling, call the planning portion
of `sdlc-test`. Follow its [test-data plan](../test/references/test-data-plan.md).
Trace changed fields through lineage to primary inputs and upstream jobs, resolve
existing clients and effective Alpha datastores through Contx, and read the live
Alpha Airflow schedule and recent producer states. Then inspect the exact Azure
files or partitions with bounded read-only checks.

Retain an auditable chain from acceptance criterion to source revision, upstream
producer, Contx client/resource, Azure path/version, qualifying field values,
and live Alpha timing. Record the queries, collection times, scope, and gaps in
`research-plan.md`; link the test plan. A client entry, file listing, or scheduled
DAG alone does not establish adequate test data.

If data is inadequate, propose the smallest upstream generation or isolated
fixture strategy. A plan to download a file, preserve its current content under
`path/to/currentname-versionog`, and upload a modified file under its original
name must identify exact Alpha paths, reader selection, schedule conflicts,
mutation permissions, and restoration. Use the testing reference for the full
plan. Discovery proposes this option; it does not write files or run producers.
Pass the evidence and unresolved choices to Grill with Docs.

## Research questions

Use this structure for each uncertainty that affects the design. Mark fields
that do not apply with a reason. Keep unresolved fields explicit.

```markdown
## Question: <specific uncertainty that affects the design>

- Problem: expected behavior, observed behavior, impact, and scope.
- Hypothesis: proposed cause and the mechanism linking it to the symptom.
- Alternatives: competing causes, including missing or stale evidence.
- Prediction: what should be observed if this hypothesis is correct.
- Falsification: what observation would reject this hypothesis.
- Connections: required entries from the connection table and why each is needed.
- Evidence plan: the smallest comparison that separates the candidate causes.
- Code to call: exact skill/tool or reviewed command, purpose, inputs, and bounds.
- Notebooks: source path, target, client/window parameters, review status, and
  expected output; write "not needed" with a reason when static evidence suffices.
- Test data: qualified source path and lineage/Contx/Alpha timing evidence, or
  missing coverage and a proposed generation/fixture plan.
- Baseline: known-good version, partition, or run and why it is comparable.
- Observations: evidence-ledger links, collection date, and relevant findings.
- Conclusion: supported, rejected, or unresolved; include conflicting evidence.
- Solution: evidence-supported candidate change, trade-offs, and affected consumers.
- Verification: how the candidate would be checked before and after implementation.
- Open questions: missing data, access gaps, assumptions, and required decisions.
- Stop condition: evidence threshold, query limits, or blocker ending this pass.
```

A supported hypothesis is limited to the inspected scope. When evidence cannot
distinguish causes, retain the alternatives and identify the next discriminating
check. Do not label a proposed solution as implemented or validated.

## Reproducible evidence record

Maintain an evidence ledger in the plan. For each completed check, retain:

- The question, source path or safe URL, source revision or document version,
  collection time in UTC, and the exact inspected scope.
- The skill/tool or reviewed command, non-secret inputs, target, client, UTC
  window, and row/file/time limits. Use secret variable names where needed.
- Query or notebook source path, prerequisites, ordered reproduction steps,
  and expected output shape. State when live data prevents exact reproduction.
- Completion status and a concise observation, including empty results,
  unavailable sources, conflicts, and coverage limits.
- The conclusion this evidence supports or rejects and the next check, if any.

Log resources actually inspected separately from planned resources. Preserve
prior findings; append corrections with their evidence instead of rewriting
history. Keep raw results and restricted execution metadata in approved internal
storage only. Human-facing records use descriptive question labels and safe
source links. Do not expose internal research, experiment, attempt or trace IDs,
agent digests, or retained metric names and values. Business acceptance criteria
remain explicit; do not copy internal evaluation telemetry into them.

## Sources and what to call

Choose sources from the question; do not query every service by default. Resolve
the live tool schema and canonical skill before calling it. The names below are
capability routing guidance, not invented executable signatures. Report missing
tools or scripts instead of substituting an unreviewed command.

| Source | Skill, tool, or code | Why and evidence to collect |
| --- | --- | --- |
| Jira requirements and linked work | `sdlc-ticket-intake` or `de-action-jira-intake`, then the connected Jira read tools | Establish requested behavior, acceptance criteria, dependencies, and conflicting requirements. |
| Repository implementation and tests | `de-action-repository-examples`; `rg -n '<literal>' <scoped-path>`, `git log -- <path>`, `git show <commit>:<path>` | Trace behavior and prior changes; pin relevant paths and commits. Tests show intended coverage, not runtime success. |
| Harness procedures | `de-action-harness-discovery` | Find existing resource increments, sizing, and Data Explorer procedures; retain canonical paths and applicability. |
| Specs, ADRs, runbooks, API contracts | Scoped repository reads; connected Confluence search/read when relevant | Find architecture decisions, schema ownership, operational constraints, and prior incidents. Note document age and conflicts with code. |
| Prior PRs and CI/deployment evidence | Connected GitHub or Azure DevOps read tools | Find comparable changes and confirm which version actually reached the environment. A merged PR alone does not prove deployment. |
| Connection status | `check` for only the required targets | Distinguish inaccessible evidence from a product failure. Authentication does not prove compute or data permissions. |
| Client and datastore identity | `resource-discovery`: `lookup_contx_resources`, `lookup_azure_resources` when available | Resolve the exact client, environment, storage, database, region, and resource ownership without guessing paths. |
| Job and column relationships | `explain-lineage`: existing lineage search then `explain_node` when connected | Map producers, consumers, columns, and snapshot coverage; check source pins and staleness. |
| Structural contracts and replay impact | `lineage-review` or `lineage-impact` as applicable | Check compatibility and affected downstream replay scope. Unknown coverage is not proof of runtime equivalence. |
| Airflow state and logs | Connected Airflow read tools such as `get_dag_status`; use `prod-support` for exact task evidence | Separate DAG existence/paused state from task failures; retain bounded state, task metadata, relevant logs, and timing. Never clear or retry during discovery. |
| OMS workload evidence | `remote-data`: `query_job_evidence` or `query_oms` | Correlate the exact workload with bounded execution evidence. Keep production-support classification in its owning skill. |
| Databricks transformations | `remote-data`: `list_remote_data_targets`, `make_databricks_notebook`, then reviewed `run_databricks_notebook` | Inspect schemas, counts, joins, or field propagation on the correct DE or RA target. Retrieve terminal output through the approved Jobs API workflow. |
| ADLS source partitions | `remote-data`: `make_adls_notebook` | Check declared dataset paths, versions, formats, file presence, schemas, and bounded population counts. |
| Snowflake and Data Explorer surfaces | `remote-data`: `make_snowflake_notebook`; `de-action-data-explorer-update` for source definitions | Compare stored schema, view projections, and field availability with upstream contracts. Name the environment explicitly. |
| Resource pressure and sizing | `de-action-resource-sizing`, canonical `prod-support` sizing references and connected sizing tools | Compare input size, concurrency, resource limits, and failure evidence before proposing more memory or CPU. |
| Data suitable for later testing | `code-test` data-selection guidance | Identify primary datasets that exercise the changed fields. Use discovery portions only; deployments and reruns belong to later stages. |
| External standards and vendor behavior | Web search/open of official documentation or primary research | Verify version-specific API behavior and technical assumptions. Public documentation cannot prove local behavior. |
| Domain knowledge and decisions | Focused user interview; linked SME documentation | Resolve business meaning and constraints that code cannot establish. Record provenance and remaining disagreement. |

If analysis uses the Researcher snapshot, follow the repository's required
semantic-sync dry run and synchronization before relying on it. Do not inspect
protected Researcher implementation trees or create a second semantic service.

## Notebook and query discipline

Use notebooks only when source inspection cannot answer the question. State
why remote execution is needed and which hypothesis the output will distinguish.
Follow the selected `data-platforms` target guide. Pin client, environment, dataset
version, UTC window, row/file limits, and the exact source revision.

Review generated SOURCE before submission; retain its digest internally and
submit that exact reviewed source on an approved existing cluster. Read data
without persisting transformed or synthetic production data. Prefer bounded
aggregates to raw rows. Record absent fields, null fields, missing partitions,
and empty results as distinct observations. Compare like inputs across baseline
and candidate versions only when the approved scope includes that comparison.

Do not treat a submitted notebook as a result. Retrieve terminal status and
bounded output, or report execution as incomplete. The reviewed read-only notebook submission above is permitted within the
authorized scope. Do not install dependencies, start compute, deploy, trigger
pipeline or remediation jobs, or modify source data to collect evidence. Follow cloud-only restrictions where applicable; do not run Python
locally in a cloud-only checkout.

## Handoff

Return the research-plan path, problem statement, cause map, supported and
rejected hypotheses, evidence links, candidate solutions, and unresolved gaps.
Pass decisions requiring user input to Grill with Docs. Pass before/after
verification proposals to the spec; do not claim they have already passed.
Resolve and call `sdlc-communication` for the completed step's HTML explanation.
If it is unavailable, report the missing capability and return the retained plan. Keep
internal execution metadata and retained metric names/values out of all
human-facing records, tool output, and communication.

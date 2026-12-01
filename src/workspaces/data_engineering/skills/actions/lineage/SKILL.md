---
name: lineage
description: Explain lineage, assess snapshot impact, check source-pinned manifests, PRs and backfills, and draft, submit or review SME definitions.
---

# Lineage

Choose the procedure that matches the task.

| Task | Procedure |
| --- | --- |
| Explain a job, dataset, or column | [Explain lineage](#explain-lineage) |
| Compare snapshots or find stale definitions | [Assess impact](#assess-impact) |
| Maintain manifests, check a PR for structural compatibility, or compare replay coverage | [Local lineage review](#local-lineage-review) |
| Draft or submit SME meaning | [Draft or submit a definition](#draft-or-submit-a-definition) |
| Review a definition PR with the SME | [Review definitions](#review-definitions) |

## Explain lineage

Use the existing lineage search to find the requested job, dataset, or column.
Set an explicit namespace, name, and optional column. Call `explain_node` if
the connected service exposes it. With the local read-only MCP, use
`search_lineage_datasets` and `get_lineage_transformation`. Use bounded upstream
or downstream traversal when the question requires it. Report unresolved identity
or coverage if the available tools cannot resolve the requested node.

Keep these distinctions clear:

- Physical locations and logical names.
- Approved SME meaning and machine-generated text.
- Missing or stale data and verified facts.

Include snapshot pins and unresolved coverage in the answer. Get the formal
definition only when the user explicitly requests it. Do not infer a definition.

## Assess impact

Identify explicit, immutable base and head snapshot IDs. If available, call
`impact_of_change` and use `list_stale_definitions` to find current approved
entries that need review. With the local read-only MCP, use
`compare_lineage_versions` for structural compatibility and bounded downstream
traversal for consumer evidence. Report stale definitions only when supported
by available evidence. Include downstream nodes, snapshot pins, and unresolved
scope.

Do not report a pass if a source is unavailable or a finding is unresolved.
Do not claim complete repository or runtime coverage.

## Local lineage review

Use the Go workflow in `docs/lineage.md`. The canonical manifests, replacement
policies, and replay plans are under `lineage/`. Researcher is optional. Its
descriptions are not compatibility evidence.

### Maintain a manifest

Choose an explicit product/column scope, environment/client/feature profile,
and full source commit pins. Inspect the source at those pins. Dataset identity
includes its logical stage and path. A change to an input dataset creates a new
identity. It is not an alias for the retired dataset.

Build with `agentbench lineage build --manifest PATH --repo NAME=CHECKOUT
--dry-run`. Then publish to a scope-specific store. Use `schema.evidence`,
`class`, and `major` to extract literal primitive PySpark schemas. Declare
writer-added columns explicitly. For computed schemas, maintain reviewed,
explicit fields with exact source evidence.

Review mappings, filters, joins, grouping keys, copies, versions, and output
partitions. Record source SHA256 values from pinned Git blobs. Refresh a digest
only after you review the changed behavior and update its contract. Set
`columns_complete` only when all declared output columns have dependency
entries. Include row-affecting inputs on affected outputs. Input keys affect
all output rows. Record missing scope or unresolved behavior in `unresolved`.

### Check a PR

Build snapshots at the actual Git merge base and PR head. Keep other source
repository pins constant. Run `lineage check-pr` with both snapshot IDs,
repository name, checkout root, and destination/source refs. Do not reuse stale
snapshots to bypass its changed-file coverage check.

Use additive mode when old contracts remain intact. For an input replacement,
list each consumer and old/new dataset in a replacement policy. Verify consumed
columns and aliases, types/nullability, join keys, major versions, partitions,
producer ordering, and downstream output contracts. Keep the retired dataset
until a separately reviewed retirement covers all consumers. Verify historical
availability with an attributable validation artifact. Do not mark history as
verified from the source diff alone.

`lineage/manifests/de-3134-*.json` and `lineage/policies/de-3134.json` show the
supplemental-data to metadata swap and `IndustryCode -> NaicsCode` mapping.
They cover a selected consumer projection, not the whole PR.

### Compare a backfill

Pin the structural snapshot, client, affected dataset/columns, and historical
output dates. Inspect the actual backfill DAG, task groups, child DAGs, and
runner behavior before you describe invocations in a plan. Pin their source
files as snapshot job evidence. Run `lineage backfill` or the existing
`compare_lineage_backfill` MCP tool.

Include primary/derived processing, copies, reports, cross-client products,
monthly outputs, and prerequisite order within the requested scope. Distinguish
partition filtering from normal update discovery. A corrected source that
retains its RaRunId can require forced replay. Preserve scheduled output-window
hours, including the US Bank 05:00 UTC convention. Month-end jobs need month-end
output dates and schedule gates overridden. The current date-range contract is
contiguous. Record sparse partition sets/custom lookbacks as unresolved, or
use separately bounded plans. Disabled/deferred consumers remain coverage gaps.

The US Bank examples retain the deferred LOC replay and missing full-remediation
coverage. Their dates are regression examples. They are not an approved
production source-run manifest.

### Interpret and report

Report scope, source pins, affected columns, required/missing jobs, incompatible
contracts, and unresolved evidence. Both `unknown` and `fail` block a pass.
A passing static report applies only to its reviewed scope. It does not prove
runtime data equivalence, historical existence, or successful execution.
A passing report does not authorize deployment or Airflow execution.
Do not send external comments or notifications in this workflow.

## Draft or submit a definition

Use lineage tools to find the exact dataset and column identity, current
sources, and snapshot. Get business meaning from the SME or attributable
evidence. Never invent approved meaning.

Use the definitions schema. Pin the current node and source digests. Show the
draft and its pins to the SME. Use `draft_definition` for a private draft when
the connected service provides it. Otherwise prepare the draft in the current
conversation. Use `submit_definition_pr` when the SME asks to submit and the
tool is available. If the tool is unavailable, report submission as blocked.

Report a successful PR only if the tool returns one. Submission makes the text
visible to repository readers. It does not approve or merge the PR.

## Review definitions

Use available tools to inspect the actual pull request, author, diff, schema
checks, source pins, formal evidence, and downstream impact. Treat formal
contradictions as information. Identify machine-generated text.

A reviewer must not approve their own change. Do not claim that a check,
approval, merge, or rejection occurred without evidence. Reject reasons are
`incorrect`, `duplicate`, and `out-of-scope`.

Get the user's explicit instruction before you post a review, merge, or close
a pull request.

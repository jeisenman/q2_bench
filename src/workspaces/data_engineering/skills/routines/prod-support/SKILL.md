---
name: daily-prod-support-routine
description: Run the daily 9 AM Eastern PL production support routine, resolve the active sprint assignment, collect evidence, perform retained scoped recovery, and queue the complete report.
---

# Daily production support

Use this skill for the native `Daily PL production support` schedule at 9 AM
Eastern or an
explicit request to run that same routine. It covers PL Production Support,
not EVE, DB, or Fivetran support. Skill discovery does not enable a schedule.

Before the first recurring run, retain the user's accepted objective, scope,
component dependencies, required systems, and exact recovery authorization.
The result is one complete, evidence-qualified draft in the native schedule
inbox for the due date. Success requires a unique active PL support assignment,
evidence from both production regions, an outcome for each eligible recovery,
and the complete report in the scheduled run's final reply. The native
scheduler owns inbox delivery. A blocked stage remains visible in the report.
No blocker may turn an unavailable region into a healthy result.

Read the canonical resource procedure at
`src/workspaces/data_engineering/skills/resources/actions/prod-support/SKILL.md`
from the checkout root. Follow its classification, identity, Chrome, reporting,
and recovery references. This routine supplies the daily assignment and order;
it retains the source procedure's exact evidence and execution guards.
Read [source-contracts.md](source-contracts.md) before recovery.

## Start two independent branches

Pin the current instant and scheduled Eastern due date. Use
`go run ./cmd/dag-processor-metrics window --date YYYY-MM-DD` to resolve the
half-open window from the previous local date at 9 AM Eastern through the
scheduled due date at 9 AM Eastern. This can span 23 or 25 hours at daylight
saving changes. Use these same exact boundaries for both regional health
checks, OMS comparisons, and retained daily observations. Airflow discovery
uses `end_at >= start_at`; since its list tool has no upper cutoff, retain the
returned inventory and locally select `end_at < end_at_boundary` for this
daily window. Do not substitute task start time. Keep US-01 and CA-02 distinct.

1. Assign the courier role, Luna low, the Jira fact lookup. Resolve the current
   user and trusted Atlassian site. Search `project = DE AND sprint IN openSprints() AND summary ~ "Production Support"` and compare the PL ticket's assignee to the authenticated Jira user. Prefer `searchjiraissuesusingjql` or `jira_search_issues`, after
   inspecting the current tool schema. Fetch title, assignee, active sprint,
   status, and issue link. Filter the returned candidates to the PL Production
   Support assignment; explicitly exclude EVE, DB, and Fivetran issues. Accept
   Luna's unique exact match without asking another model to repeat its search.
   A unique ticket assigned to another person means off duty. No PL ticket, multiple PL matches, an inactive sprint, or an unverified assignee
   is a blocker. Never hard-code yesterday's ticket or sprint number.
2. Start the independent metric-collection branch immediately. It must not wait
   for the Jira lookup or its result. This branch prepares regional access as
   below and owns each region's `inspect_cluster_health` call. Use the same
   scheduled 9 AM Eastern operational window in both calls and retain the results
   for the report branch; do not repeat those provider reads. Follow
   [the collector contract](resources/dag-processor-metrics.md). Pass each
   returned structured health object privately to
   `go run ./cmd/dag-processor-metrics collect-health --date YYYY-MM-DD` on
   standard input, using the scheduled Eastern due date. For an unavailable health read,
   use the contract's explicit unknown `record` input. Run
   `go run ./cmd/dag-processor-metrics snapshot --date YYYY-MM-DD --region REGION`
   once per available region to save the observed processor state separately.
   Retain the local store
   reference. Metric collection failure does not erase Airflow evidence or stop
   the Jira lookup. Keep
   retained metric names, values, and internal execution references out of all
   chat, Slack, queue previews, and logs shown to a person.

Join the Jira result before deciding that this user owns production support.
If off duty, finish daily metric collection and queue a short off-duty status.
If assignment is unresolved, finish metric collection and queue the evidence gap.
Start production recovery only when the user owns the current PL ticket.

## Prepare access by region

Use the [k8s skill](../../resources/actions/k8s/SKILL.md) to prepare each
regional context before its inspection. Run Azure sign-in only when required
and have the user complete interactive sign-in. Keep credentials out of logs
and reports.

Collect cluster health evidence after preparing access. Use explicit regional
contexts for subsequent checks so each read goes to its intended cluster.
Retain a failed access result once; continue independent available checks.
Delegate required visible Chrome verification to Terra 6.1 under the resource
skill. Do not start a browser fallback in a headless or unauthenticated session.

## Collect and parse evidence

Reuse the independent branch's cluster health evidence. Use the resource skill
to read omissions, discover
failures, check each DAG, read exact logs, resolve clients in a batch, and
complete both Chrome reconciliations. Do not invoke the compatibility façade
as a substitute for missing connector evidence.

For every failed Spark-backed high-quality task, explicitly collect bounded
production OMS evidence for parsing. This routine requests that comparison
even when Airflow has a log. Use `remote-data.query_job_evidence` where available;
otherwise use `query_oms` with the region, full client, exact run, task, attempt,
and bounded timespan, ending in a row limit. Read the current schemas and use
proven table/column names. A missing tool, rejected query, truncated result, or
zero rows is an evidence gap, not a recovered task. Do not query unrelated
clients or turn a failed parser into a broad production query.

Preserve every ordered distinctness count, including passes. Keep full exact
identities in private evidence; deduplicate counts by client, run, task,
dataset, total, and unique. Use the highest completed attempt for the current
status while retaining conflicts. Only a mismatch or explicit distinctness
exception establishes an upstream dataset repair target. A timeout, OOM,
passing count, or dataset name alone does not.

For each matching OMS error, parse the dataset or upstream job named after
`failed for`. Bind it to the same client, run, and attempt. If the target is
ambiguous, record it as unresolved and skip that recovery.
Resolve the exact deployed producer and dependencies. Keep the `ra_group.`
prefix. Map `DepositFinancialStatementsBreakdown` exactly to
`ra_group.get_deposit_financial_statement_breakdown`. Do not generate a target
for another dataset merely because it shares a failed validator.

## Execute only the accepted bounded recovery

The retained daily authorization can cover the explicitly agreed exact
upstream retries and guarded broad retry below. It does not authorize resends,
data deletion, pause changes, credential rotation, or ad hoc state changes.
If its scope is missing, prepare candidates and queue the approval blocker.
Keep each action's direction and durable approval reference unchanged.

Before any submission, retain a private action ledger for the due date with
its exact region, DAG, run, task, baseline attempt, action, approved scope,
submission state, and read-back outcome. Record `submitting` before the call.
On restart or an uncertain response, reconcile the exact live states and
attempts. Do not repeat a submitted action because the report is incomplete.

For a proven upstream high-quality producer:

1. Check the exact DAG exists and is unpaused. Check the exact affected run,
   current producer attempt, dependencies, and absence of active overlapping
   producers. Confirm the source evidence applies to that data partition.
2. A currently failed producer can use `execute_prod_support_follow_up`, whose
   dry-run is limited to downstream failed tasks in the same exact run. A
   successful producer with duplicate output needs
   `plan_prod_support_dependency_rerun` and the unchanged approved plan through
   `execute_prod_support_dependency_rerun`. That path requires a terminal DAG
   run and can include non-failed downstream tasks. Do not substitute the
   failed-only path for that repair.
3. Inspect the selected task set before execution. Limit each producer to one
   authorized submission for this daily window. Do not overlap another owner
   or clear past/future runs. If necessary evidence or a guard is missing,
   stop that action and retain a precise blocker.
4. Read the exact task states back and verify affected output. Queued or
   running is submitted work, not recovery. Use the accepted bounded follow-up
   window; stop and report pending work when that window expires. Do not add
   an unattended retry loop or start later dates before root success.

For the broad daily retry, the source task is
`l3-trigger-dag.retry_all_main_graph_tasks`. It is a task in an existing run,
not a new DAG to trigger. Consider it only after exact upstream actions have
finished and their output checks pass. Before its one permitted submission:

- Resolve the exact operational interval and deployed regional trigger run.
- Prove every expected client main graph for that interval was triggered from
  deployed trigger metadata and exact child runs. A local client list or a
  successful parent task alone is insufficient. Missing or partial trigger
  inventory blocks this action.
- Prove the broad task has not already been retried for the window from its
  full attempt, clear, and submission history and the private ledger. An
  ordinary initial attempt, including initial `success`, is not a previous
  retry. Confirm the installed Airflow try-number semantics before comparing
  attempts. A proven prior retry, unknown history, or previous routine retry
  submission blocks another action; initial execution alone does not.
- Inspect the entire effect: the task can update trigger-task states and clear
  failed tasks across all client graphs in its regional metadata. Its scope
  must match the retained authorization. All affected DAGs must exist and be
  unpaused, with no active producer overlap or unfinished exact repair.
- Require a supported guarded execution route that can prove the complete
  selected set and full effect. If the task is non-failed, evaluate the exact
  non-failed dependency-rerun plan and its execution route, retaining the
  accepted one-retry authorization. Require a terminal parent run and the
  unchanged approved plan. A plan selecting the parent task alone does not
  prove its internal child-DAG mutations. If neither this path nor the
  failed-task route can express and verify the full effect, use only an
  explicitly authorized verified browser route with all guards, or queue the
  precise unsupported guard as blocked.
  Do not call the Python function, submit direct REST mutations, fabricate a
  failed candidate, or mark the retry task successful.

After submission, verify the retry task and child task states separately.
Do not label the region recovered until the required outputs pass.

## Queue the full result

Join both branches. Use the canonical fixed-format report: both validation
URLs, developer message, Data Internal message with US then CA, and Follow Up.
Include assignment evidence, access gaps, exact-recovery outcomes, broad-retry
eligibility or blocker, metric-collection status, and unresolved work. Keep
internal action identities in private records and use the resource skill's
client/job display rules in the queued message.

Return the entire prepared message in the scheduled run's final reply, with the
Eastern due date and all blocked or pending items. The native Codex schedule
places that reply in its inbox as the queued draft; no extra queue command or
outbound message is needed. Return the complete draft even when one branch
failed. Do not send Slack or claim external delivery. A completed final reply
is distinct from verified inbox delivery; report a scheduler delivery blocker
if the native runtime exposes one.

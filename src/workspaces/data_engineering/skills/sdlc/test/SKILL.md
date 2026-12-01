---
name: sdlc-test
type: workflow
description: Plan qualifying Alpha test data and run a bounded develop, coordinate, deploy, and isolated-job validation loop against an accepted specification.
when_to_invoke: During test planning in discovery and grilling, and for authorized Alpha validation before PR filing.
---

# Test and Alpha loop

Own the test plan, iteration state, and evidence. The harness owns iteration;
this skill does not create an agent runtime. Use `code-test` for source-data
qualification and result checks, `deploy` for deployment, `resource-discovery`
for client/datastore identity, `explain-lineage` for dependencies, and
`data-platforms` for reviewed bounded reads. Resolve each skill and live tool
schema before calling it. Do not invent missing trigger or polling tools.

## Plan data before implementation

Discovery supplies the evidence path defined in
[test-data planning](references/test-data-plan.md). Grill with Docs includes it
in the accepted spec. Planning is read-only. It does not start an Alpha loop,
change Azure files, reserve Alpha, deploy, or launch jobs.

For every acceptance criterion, establish:

- The input condition needed to exercise the behavior, expected output, and
  baseline comparison. Include relevant null, missing-field, boundary, join,
  duplicate-key, and unchanged-consumer cases; mark inapplicable cases with reasons.
- The exact client, Alpha datastore, dataset version, format, partition, UTC
  window, source file selection, producer, and downstream consumers.
- Proof that the data qualifies. A file's existence is insufficient. Each
  required field must be present with qualifying values; include non-zero or
  boundary values when the behavior requires them. Preserve key relationships.
- The approved way to obtain missing data, provenance, isolation, cleanup, and
  rollback. Synthetic fixtures are labeled and cannot prove natural population.
- Baseline and candidate checks, required deployments, approved Alpha job
  execution mechanism, evidence locations, and regression checks.

Data readiness is `qualified`, `fixture proposed`, or `blocked`, with reasons.
Do not claim a test is runnable while its data or execution access is unresolved.

## Establish the loop contract

Before any repeated agent, implementation, review, or retry cycle, confirm with
the user and record in the spec:

1. The numeric objective and measurement, including required passing criteria.
2. The behavior to change and the excluded behavior.
3. Component parts, dependencies, repositories, and affected consumers.
4. Required systems and access: lineage, Contx, Azure, live Alpha Airflow,
   Slack, deployment pipelines, and the Alpha Kubernetes context/namespace.

Also confirm the iteration/deployment budget, polling deadlines, stop conditions,
reservation scope, and authorized actions. Record whether commits, pushes,
deployments, job runs, and fixture writes are covered. Follow the owning Factory's
cycle budget; do not silently increase or reset it. Authorization persists within
its recorded scope. A new in-scope commit alone does not require another request.
This skill definition is not approval to execute a loop or write test data.

## Run one Alpha iteration

Repeat these steps only within the confirmed contract:

1. **Qualify the inputs.** Recheck the accepted file/partition and current schema
   and values with `code-test`. Record changes since discovery. If data is no
   longer adequate, stop the test and return to the approved data plan.
2. **Develop the code.** Apply the smallest supported change against the accepted
   spec. Run required repository checks in the permitted environment. Record
   the exact commit and baseline. Commit or push only within existing authority.
3. **Coordinate Alpha.** Read retained ticket/session state for an active claim:
   owner, date, thread link, handoff, and release status. If no valid claim is
   recorded, read the current Slack coordination thread and newer Alpha messages.
   Follow `deploy`'s Alpha coordination procedure. Memory avoids duplicate claims;
   it does not prove that the environment is still free. Re-read immediately
   before each deployment or pending approval that can change Alpha. Pause on
   occupied or unknown availability. Do not post claims or releases without
   messaging authorization.
4. **Deploy required artifacts.** Give `deploy` the exact commit, Alpha target,
   changed paths, required stages, and expected verification. Count each
   deployment attempt against the agreed budget. Continue only when every
   required stage succeeds and the deployed artifacts are verified. Evidence
   from an earlier commit does not validate the current commit.
5. **Run the isolated change.** Use the reviewed execution plan below to run the
   smallest Alpha job that exercises the change. Inspect live Airflow timing;
   use a run after deployment, or a reviewed isolated Kubernetes job with the
   exact deployed artifacts. Do not overlap scheduled writers or reuse a pod
   that loaded old code. Wait for terminal results, within the agreed deadline.
6. **Validate the result.** Compare expected and observed schemas, values,
   population, row/key counts, joins, and required downstream delivery. Run the
   planned regression checks. Distinguish execution success from data correctness.
   When downstream recomputation is required, use `code-test`/`alpha-test` for
   the reviewed exact task selection; do not clear unrelated clients or runs.
7. **Record and decide.** Append the iteration evidence, result, defect, and
   remaining budget to the test record. On failure, identify the supported cause
   before changing code. Return to step 1 for an in-scope fix. Stop on a blocker,
   scope change, unknown cause requiring a decision, exhausted budget, lost
   reservation, missing access, or withdrawn authority. Do not retry unchanged
   code and inputs without an evidence-backed reason.

"Until complete" means all agreed criteria and required regression checks pass.
It does not remove budgets or stop conditions. If review changes the code,
repeat the affected validation and review within the same retained contract.

## Isolated execution with kubectl

Use the repository's supported Alpha job launcher or reviewed Job manifest.
Resolve its real commands before execution. Pin the Kubernetes context,
namespace, image/package version, entrypoint, resource limits, service account,
client, input window, and output destination in the spec. Verify that every
resource and credential reference belongs to Alpha. Avoid secret values in
commands and retained manifests.

Review the manifest and server dry-run before creation. Inspect live Alpha DAG
state and schedules first: a standalone Job is not isolated merely because it
has a unique name. Prove that its outputs cannot collide with scheduled tasks
or another test. Use an isolated output prefix when supported; otherwise
coordinate an exclusive run and restoration in the accepted spec.

Use explicit `--context` and `--namespace` on kubectl calls. Retain the approved
manifest/launcher source, submission and completion times, bounded status and
logs, exit reason, and dataset checks. Preserve diagnostic evidence before
cleanup. Remove only resources created for this test, within the approved
cleanup plan. A pod exit of zero does not establish DAG wiring or scheduler
correctness; include a live Airflow check when those contracts changed.

If no reviewed launcher or manifest exists, record the execution gap and resolve
it in grilling. Do not guess a pod command or substitute production resources.

## Evidence and handoff

Keep `test-plan.md` and `test-results.md` alongside the investigation's
`research-plan.md`, or link the repository's existing equivalent. `deploy` owns
`deployment.md`; link its commit and stage evidence instead of duplicating it.
For each iteration retain input provenance, fixture status, code/artifact
version, reservation evidence, job selection, expected/observed results,
regressions, cleanup/restore status, and remaining budget. Retain restricted
execution metadata only in approved internal storage; human-facing records
follow repository output rules and contain no raw production payloads or secrets.

Return `passed`, `blocked`, or `failed`, with criterion-level proof and gaps.
Pass current-code evidence to code review and File PR. Planned checks, queued
jobs, and completed deployments alone are not passing test evidence.

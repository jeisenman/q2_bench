---
name: factory
type: workflow
description: Coordinate ticket delivery through separate development skills.
when_to_invoke: When asked to specify or complete a ticket through the factory.
---

# Factory

Coordinate the work. Call separate skills for each stage.

Do not create, rewrite, or substitute for those skills. Each skill must remain
usable on its own. If a required skill is missing, report the dependency and stop
that stage.

The skill names below define the required interfaces. Resolve them against the
skill registry before execution.

## Communication Agent

Call the separate Communication Agent to work with the user as Factory
progresses. Give it the agreed spec, repository and deployment sequence,
current stage, evidence, and unresolved decisions.

Upon delivering the spec, have the agent translate it into diagrams,
interactive quizzes, and learning visualizations grounded in that spec.

The agent is a separate dependency, not a skill Factory writes itself. Its
learning role does not change deployment permissions or PR success criteria.
Teach alongside Factory while implementation continues. Quizzes are optional;
do not wait for quiz answers or completion before proceeding with implementation.
Offer repository tours and egg hunts only during implementation; these are
optional learning activities delivered in chat. Required spec diagrams remain
part of the delivered spec. Existing approval and validation gates still apply.

## Inputs and state

Require:

- Ticket and owning repository.
- Requested outcome.
- Repository decision spec.
- Pinned plugin version.

Resume existing ticket state. Retain agreed success criteria, permissions,
validation evidence, and deployment-cycle usage.

## 1. Grill with docs

Call `grill-with-docs`.

Require its output to establish:

- The behavior to change.
- A measurable objective and specific success criteria.
- Components, dependencies, and required resources.
- The implementation scope and regression risks.
- The test plan, including required environments and evidence.
- Stop conditions and deployment limits.
- Deployment planning: how, when, and who should deploy.

Maintain the authoritative decision spec at qtwo_bench/docs/specs/<spec-name>/spec.md.
Use the shared qtwo_bench/GLOSSARY.md for agreed domain terms across all specs
and participating repositories.

Ask during grilling:

> Do you approve deploying to Alpha, or should deployment wait until the
> code is stable?

Finish with connection checks for every service needed to implement and test
the change. Fix failed connections before coding unless the user explicitly
chooses to continue with mocks.

Mocks cannot satisfy a success criterion that requires real integration evidence.

Proceed after agreement. Specification-only requests stop here.

## 2. Implementation

Call `implementation` with the agreed spec and test plan.

Use the proof and review discipline from the adapted `full-stop` policy.
Implementation must return control to Factory before deployment or PR filing.

Require Implementation to call separate skills for:

1. **Discovery**
   - Find relevant implementations, tests, and repository conventions.
   - Reuse existing abstractions and styling.
   - Avoid duplicate logic.

2. **Lineage check**
   - Identify affected datasets, jobs, fields, and downstream consumers.

3. **Formal lineage check**
   - Validate applicable structural contracts and compatibility.
   - Report unknowns explicitly.

4. **Implementation**
   - Make the smallest change that satisfies the agreed behavior.

5. **Regression checks**
   - Verify the changed behavior and relevant existing behavior.

If a check is not applicable, require a recorded reason.

Implementation does not grant permission to push, deploy, file a PR, or merge.

## 3. Test

Call `test` with the test plan agreed during grilling.

The Test skill chooses the approved sequence and calls separate skills as needed:

- `find-data`: identify qualifying inputs and expected results.
- `deploy`: deploy the required artifacts to the approved environment.
- `airflow-alpha-trigger`: trigger the exact approved Alpha job or DAG.
- `watch-tests`: follow execution through a terminal result.
- `luna-poll`: perform bounded status polling for long-running work.
- `databricks-submit`: submit scoped validation when the test plan requires it.

Do not deploy or submit a job merely because the capability exists.

Require observed results. A queued deployment, submitted notebook, or running
Airflow task is not passing evidence.

### Alpha controls

- Require recorded approval before deployment.
- Check the Alpha coordination thread before each deployment.
- Pause if Alpha is occupied or its availability is unknown.
- Repeated deployments require approval covering the repeat scope.
- Default to five deployment cycles.
- Each deployment attempt counts, including failed attempts.
- Local coding, tests, and polling do not count.
- Reserve one cycle; request a higher limit before consuming the reserve.
- Plugin upgrades do not reset the count.

## 4. Review and correction

Call the separate review skill against the current change and its evidence.

If review or testing finds a defect:

1. Return the finding to Implementation.
2. Rerun affected tests and regression checks.
3. Review the resulting change again.

Continue only within the agreed scope, permissions, and cycle limits.
Return material scope changes to grilling.

## 5. PR gate

Call the PR-filing skill only when:

- Every agreed success criterion has passed.
- Required regression and integration evidence is complete.
- An agent has reviewed the current code.
- The user has explicitly authorized the push.

The user can override an agent's recommendation. That does not waive the
requirement for passing success criteria before PR filing.

Leave the PR open and unmerged.

## Handoff

Report:

- What changed.
- Which success criteria passed and their evidence.
- Review outcome.
- Remaining risks or blockers.
- Deployment cycles remaining.
- PR link, when filed.

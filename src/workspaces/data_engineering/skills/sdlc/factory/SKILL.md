---
name: sdlc-factory
type: workflow
description: Coordinate data engineering delivery through separately callable SDLC skills.
when_to_invoke: When asked to run the data engineering software development lifecycle.
---

# SDLC Factory

Draft orchestration contract. This scaffold does not invoke stages or authorize
external actions.

## Inputs

- Jira ticket or a clear statement that no ticket exists.
- Desired behavior and measurable objective.
- Owning repository or repositories.
- Required systems and resource connections, once discovery establishes them.

## Stages

1. Identify whether or not discovery needs to happen or if there is already a clear ticket name
and objective. If not, call `ticket` and `discovery`. Capture ticket scope, repository
   examples, harness procedures, and an auditable lineage/Contx/Azure/live Alpha
   Airflow test-data path with source links.
2. Call `grill-with-docs`. If simple PR, grilling may not be necessary, such as provisioning a client for a data product. Ask 4 focused questions at a time. Continue
   discovery while recording user answers and confirmed facts. 
3. Call `spec-review`. Require behavior, success measures, dependencies,
   architecture, examples, style constraints, before/after checks, and an approved
   plan for missing test data, isolation, cleanup, and rollback.
4. Qualify the agreed test inputs with `sdlc-test`, then execute the accepted
   spec and optionally call `implementation-learning`.
5. Call `sdlc-test` for the agreed baseline, candidate, and regression checks.
6. Call `code-review` after implementation and required checks.
7. Call `sdlc-test` for the Alpha loop within confirmed scope, permissions,
   budget, and stop conditions. It qualifies data, develops an evidenced fix,
   checks Alpha coordination, invokes `deploy`, runs the reviewed isolated Alpha
   job, and validates results. Re-review changed code before the PR gate.
8. Call `file-pr` only after criteria pass and push authorization is explicit.
9. Call `communication` for the completion message only when the user has
   authorized that destination and action.

## Gates and handoff

Stop at unresolved scope, missing required connections, failed criteria, or
missing authorization. Return the stage, evidence, open decisions, and next
required input. Do not infer permission from the existence of a tool. Detailed
action contracts are listed in `../../actions/README.md`.

## Software Hygeine
- Look around the repository to drop any unneeded worktrees to keep the environment neet and tidy.
- At the end of each cycle, identify unnecessary or misleading direction from the SKILLS and what 
did not work. 
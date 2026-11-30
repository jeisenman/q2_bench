---
name: grill-with-docs
type: skill
description: Establish an evidence-backed implementation spec through adaptive question batches.
when_to_invoke: Before implementing a ticket or material scope change that needs a shared spec.
---

# Grill with Docs

Draft for review. This document does not install or invoke the skill.

Call the separate `grilling` skill using the documentation and completion
contract below. Do not write, replace, or silently substitute for that skill.
The procedure must also remain usable without Factory.

## Gather evidence

Read the ticket, repository instructions, relevant implementation, existing
examples, tests, and supporting documentation before asking questions.
Investigate facts available through approved tools. Ask the user for decisions,
constraints, and information that the sources cannot establish.

Identify every required repository and how their changes depend on each other.
Record uncertainty and conflicts explicitly; do not present assumptions as facts.

## Interview in batches

Ask related, independently answerable questions in a numbered batch. Keep each
question focused. Use answers to select the next batch; defer dependent
questions until the answer selecting their branch is known.

After each batch, update accepted decisions, measurable criteria, and open
questions. Send another batch when answers expose new questions or conflicts.
Do not repeat settled questions without new evidence or prolong a completed
interview. Learning quizzes are not part of the readiness gate.

## Maintain the authoritative documents

Use qtwo_bench/docs/specs/RA-####-{descriptive_name}/spec.md. A spec can map one
or multiple tickets to multiple repositories. Record the ticket represented in
the name and every additional related ticket.

Use the shared qtwo_bench/GLOSSARY.md for agreed domain terms. Do not create a
separate glossary per ticket or repository. Keep implementation decisions in
the spec and use ADRs for substantial trade-offs that need a retained rationale.

Create docs/specs/<spec-name>.md pointers in participating repositories linking
to the authoritative spec. Keep one authoritative copy. Preserve changes in Git
without pushing until the user declares when to push.

## Required spec output

Record:

- The behavior to change and a measurable objective.
- Required success criteria, implementation scope, and regression risks.
- Component dependencies, required repositories, and resource connections.
- System-context, data-flow, and deployment-sequence diagrams.
- The test plan, stop conditions, and deployment limits.
- Deployment planning: how, when, and who should deploy.
- Accepted decisions, source evidence, assumptions, and unresolved blockers.

For each success criterion, record its test, required data, environment,
expected result, and evidence location. Distinguish real and mock evidence.

List deployments in execution order. Each entry records the repository,
artifact/version, environment, deployer, prerequisites, validation, and rollback.
Record the prerequisite for moving to the next deployment.

Changes to scope, success criteria, deployment order, or permissions require
renewed user agreement. Record factual corrections directly with their evidence.

## Preflight and approval

Ask: "Do you approve deploying to Alpha, or should deployment wait until the
code is stable?" Record the answer and its scope.

Call the separate DE `check` skill for every resource needed to implement and test
the change. Fix failed connections before coding unless the user explicitly
chooses mocks. Mocks cannot satisfy required real-integration criteria.

Require explicit user approval of the written spec before handing off to
Implementation. Include the agreed test plan and remaining permissions.

Alpha deployment coordination is a separate availability check. Use the newest
Deployments/Alpha Usage thread in #data-internal and follow the deploy skill's
alpha-coordination reference before each deployment. A check from a previous
day is not current evidence. Occupied or unknown availability pauses deployment;
approval is not an environment reservation. Do not post to Slack without the
user's authorization.

## Handoff

Return the authoritative spec path, ticket/repository map, ordered deployment
plan, validation matrix, preflight results, recorded approvals, and blockers.
Do not begin coding, deployment, a retry loop, push, or PR filing as part of
this skill. Factory or the user's next instruction owns the next stage.

The separate Communication Agent may offer optional repository tours, egg
hunts, quizzes, and learning visualizations in chat during implementation.
These activities never block implementation or replace spec approval.

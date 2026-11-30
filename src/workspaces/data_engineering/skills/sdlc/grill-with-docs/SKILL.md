---
name: sdlc-grill-with-docs
type: workflow
description: Interview the user and build an evidence-backed implementation specification.
when_to_invoke: Before implementation or a material scope change.
---

# Grill with Docs

Turn a ticket or proposed change into a specification the user can approve and
an implementer can plan from. This skill performs discovery and specification;
it returns control before implementation.

## Method and source

Adapted from the community [Superpowers brainstorming skill](https://github.com/obra/superpowers/blob/main/skills/brainstorming/SKILL.md),
consulted November 30, 2026. This is a local adaptation, not an Anthropic
standard or an installation of Superpowers.

Read existing work before questioning the user. Ask one consequential question
at a time, starting with purpose when it is unknown. Compare two or three viable
approaches, explain trade-offs, and recommend one. Review the design in small
sections and invite corrections. Scale the document to the work. Obtain approval
of the written design before planning implementation.

## Discover while interviewing

Read repository instructions, tickets, linked requirements, relevant code,
tests, and past examples. Resolve facts through available tools before asking
the user. Continue discovery as answers reveal new dependencies. Use existing
ticket-intake and discovery skills when available; report missing capabilities.

Keep an evidence ledger in the spec: source path or URL, relevant finding, and
any uncertainty. Distinguish source facts, user decisions, and agent proposals.
Do not record a proposal as accepted until the user accepts it. Avoid reopening
settled decisions unless new evidence conflicts with them.

Ask a focused question about the highest-impact unknown. Explain what its
answer changes. Use open questions for intent and concrete choices for known
trade-offs. Do not turn the interview into a fixed questionnaire. In education
mode, explain relevant internals and check understanding; otherwise do not quiz.

Before any repeated implementation, review, or retry cycle, confirm with the
user the numeric objective and measurement, changed behavior, component parts
and dependencies, and required resources or connections. Record the agreed
scope and stop conditions. One discovery pass is not an iteration loop.

## Write the specification

Use `docs/specs/RA-####-{descriptive_name}/spec.md` in qtwo_bench. For work
without a ticket, use a descriptive directory under `docs/specs/`. Keep one
authoritative spec across repositories; participating repositories link to it.
Use the shared `GLOSSARY.md` for agreed terms.

Include the following, with detail proportional to the change:

- Current behavior, intended behavior, purpose, scope, exclusions, and failure
  conditions. State observable outcomes before implementation details.
- Ticket/repository map, component owners, dependencies, resource connections,
  and access gaps. State which facts still need confirmation.
- Applicable past examples with source paths and differences; style rules from
  repository instructions and nearby code.
- Chosen approach, alternatives, reasons, and decisions left to implementation.
  Prefer the smallest design that satisfies the agreed behavior.
- Architecture, interfaces, data contracts, error behavior, compatibility,
  lineage impact, and operational constraints.
- System-context, data-flow, and ordered deployment diagrams. Mark a diagram
  inapplicable with a reason when there is no corresponding change.
- Deployment artifacts, environments, deployer, prerequisites, rollback, and
  validation required before the next deployment. Record authorization scope.
- Risks, open questions, stop conditions, and accepted decisions.

For every success criterion, record baseline behavior, changed behavior, test
method, required inputs, environment, expected result, and evidence location.
Include regression checks. Identify checks that require real data or remote
execution; mocks do not satisfy real integration criteria.

For data engineering changes, specify which jobs must finish, where data must
arrive, and how values and downstream consumers will be checked. Define required
structural and formal-lineage checks, coverage limits, and unknowns. If lineage
efficiency matters, agree on a measurable cost or duration target and baseline.
Do not equate a scoped lineage pass with complete runtime data equivalence.

## Agree on test data and the Alpha loop

Use `sdlc-test` to plan testing and its
[test-data reference](../test/references/test-data-plan.md) for the required
evidence path. Include Discovery's source-pinned lineage, upstream producer
jobs, Contx clients and effective Alpha datastores, exact Azure paths/versions,
qualifying schemas and values, and live Alpha Airflow schedules and recent
states. Identify when data can arrive and which writers can replace it.

For each criterion, specify suitable inputs, baseline, expected output, observed
data-readiness status, and reproducible evidence. If natural Alpha data does not
qualify, compare upstream generation, another qualifying partition, an isolated
fixture, and controlled file replacement. Record the chosen method and limits
of synthetic evidence; do not accept an unproved source as test-ready.

For file replacement, review the exact original key, excluded backup key such
as `path/to/currentname-versionog`, candidate-generation source, schema and key
invariants, reservation/window, operator, approved writes, conditional version
checks, and rollback/restore plan. Approval must cover the concrete data mutation;
specification work alone does not authorize changing Azure objects.

Define the Alpha loop as: qualify data, develop code, verify Alpha coordination,
deploy requisite artifacts, run the isolated change through the reviewed kubectl
or Alpha execution plan, and validate outputs and regressions. Include explicit
context/namespace, pinned artifacts, output isolation, job and consumer scope,
Slack claim evidence, deployment permissions, iteration budget, deadlines, and
stop conditions. Confirm the four loop prerequisites with the user before it
starts. An active remembered claim avoids duplicate claims, but current Slack
availability must be checked before a deployment. The testing skill owns loop
state; deployment and data access remain with their canonical skills.

## Review, approval, and handoff

Call the separate spec-review role for a readiness check. Resolve factual gaps
from evidence; return scope decisions to the user one question at a time. Do
not start repeated review cycles without the agreed objective and limits.

Present the written spec, unresolved blockers, and agent-proposed decisions for
user approval. Approval of an idea is not approval of an unseen document.
Material changes to scope, criteria, deployment order, or permissions require
renewed agreement. Record factual corrections with evidence.

After approval, return the spec path, criteria and test matrix, repository and
deployment map, connection status, permissions, and remaining blockers to the
factory for implementation planning. Resolve any planning skill before calling
it; this skill does not assume Superpowers is installed. Do not code, deploy,
push, or file a PR as part of this stage.

Invoke `sdlc-communication` at stage completion to produce the required simple
HTML explanation with architecture, decision rationale, results, and verifiable
source links. Learning activities remain optional and do not replace approval.

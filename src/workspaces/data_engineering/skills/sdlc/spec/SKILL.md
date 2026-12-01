---
name: serr-spec
description: Define the question, use focused discovery, and agree on a measurable change. Use for SERR Spec or grill-me-with-docs.
---

# Spec

After each phase, update the [task record](../../actions/references/task-record.md)
and report the result and next action through
[stage communication](../../actions/communications/SKILL.md). Use the current
chat unless the user authorized a Slack destination and message.

Limit parallelism to 3 and prefer to use luna for subagent tasks.

## 0. Define the question
Deifne super precisely what question we are answering. 

## 1. Discovery

State the question and the decision it must support. Be super lazy and delegate discovery tasks to luna subagents. 

Discovery may be super quick if:
a) we have a prior spec that we implemented
b) we have a skill that actually would complete the spec. 
- One example of this would be KPO sizing. If you are directly asked to do an action, it is appropriate to simply reference one or more skills in a loose but coherent workflow.

For deeper discovery, adequately use any all of the resources afforded to you through subagents
- Check past Pull requests and specs.
- See current skills catalogue
- Check relevant repositories
- Data Lineage for formal lineage verification
- Dependency management and blash radius
- Deployment environment in K8s and AIrflow
- Production jobs as they appear in Airflow
- Code generation looping strategy for verification
- Formal method verification.
- Azure Databricks notebooks
- Cortex container agent to query Airflow
- For production issues, find direct evidence in AIrflow logs or within OMS logs.

Choose the sources that can answer the question:

- Similar tasks in retained qtwo_bench memory and current harness directions.
- Relevant commit messages, PR comments, code, and primary internet sources.
- Read-only proof from the target production environment or Azure DevOps.
- The desired release and production action, including existing procedures,
  required access, and unknowns that affect feasibility.

Use the [SERR model roles](../../actions/resources/model-roles.md). List
unanswered facts that could change scope, success criteria, deployment order,
or production action. Reuse verified evidence. For
independent lookups, run one focused discovery pass with parallel Luna
couriers. Give each courier a distinct question and a short evidence return.

Keep scope, synthesis, and decisions in the direction model. Use one lookup
when there is only one independent question.

Read only what can change the answer. For each material result, keep its
source, the fact it establishes, and any limit on what it proves. Distinguish
deployed behavior from source behavior and the requested production action
from a proposed action. Use [Discovery](../../actions/discovery/SKILL.md) and
the [lookup table](../../actions/references/lookups.md) as needed.

In summary, when you re-state the problem, state the problems in two ways:
1) Conversational --

## 2. Grill

Use [Grill Me with Docs](../grill-with-docs/procedure.md). Ask the single
highest-impact unresolved question after the initial evidence review. Explain
what the answer changes. Resolve facts with tools when possible and ask the
user to decide scope, trade-offs, or acceptance. Keep confirmed decisions
separate from proposals. Revisit discovery only when an answer introduces
a fact that can change the design.

## 3. Define the spec

Write the question, accepted scope, chosen behavior, and measurable success.
Give each applicable check a baseline, target, qualifying population, test
method, and pass condition. Define the denominator of each rate. Mark a
check with no qualifying evidence unverified. Include regressions for
behavior that the change could affect.

Give numbered steps to re-create the issue or baseline behavior. Name the
environment, revision, inputs, action, and expected observable result. Say
which steps were checked and where to find the evidence. Mark unrun steps
as proposed. Use a safe fixture or read-only evidence when re-creating an
issue would write to production.

Include only the architecture, resources, example, lineage, risks, and
dependencies needed to understand or test the change. If a data contract or
graph changes, trace a representative record from input to its first
affected consumer and state the applicable grain, rows, values, and checks.
If the contract and graph stay the same, identify the scoped regression
check instead.

When release or production action is in scope, record the artifact, target,
order, verification, and rollback. For a backfill or rerun, state the exact
selection and checks for missing, duplicate, or overwritten output. Use the
current deployment and test procedures for operational details.

### Review and handoff

Use the separate [spec review](../spec-review/procedure.md) before handoff.
Present the concise written spec and unresolved blockers for user acceptance.
Record the completion artifact, acceptance owner, and any remaining
deployment or production decisions in the task record. Hand accepted
implementation work to [Execute](../execute/SKILL.md).

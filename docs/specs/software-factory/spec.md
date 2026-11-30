# Software Factory and Grill with Docs

Status: design in progress. This document records agreed decisions; it does not
invoke Factory or authorize a deployment. No ticket is assigned to this design.

## Spec ownership and scope

- Authoritative specs live in qtwo_bench at docs/specs/<spec-name>/spec.md.
- Name specs RA-####-{descriptive_name}; a spec may cover multiple tickets.
- Each participating repository has docs/specs/<spec-name>.md pointing to the
  authoritative spec, rather than maintaining another copy.
- A spec can correspond to a single ticket and span multiple repositories.
- Each spec maps its ticket to the required repositories, their scope and
  dependencies, and the deployments in execution order.
- Deployment planning records how, when, and who should deploy, plus validation
  and the prerequisite for proceeding to the next deployment.
- Do not require a separate spec for every participating repository.
- All specs share qtwo_bench/GLOSSARY.md. Maintain agreed terms there rather
  than creating a glossary for each ticket or participating repository.

## Factory composition

Factory calls separate, independently usable skills. It must not create,
rewrite, or substitute for the skills it calls. Missing dependencies are
reported. Factory coordinates Grill with Docs, Implementation, Test, Review,
and PR filing through the agreed gates.

Grill with Docs establishes behavior, measurable success criteria, dependencies,
resources, implementation scope, regression risks, the test plan, stop
conditions, deployment limits, and deployment planning: how, when, and who.

Grilling uses adaptive batches of related questions. After each answered batch,
record decisions and ask another batch for unresolved or newly raised issues.
Defer questions whose branch depends on an unanswered question. Do not repeat
settled decisions without new evidence.

Every delivered spec includes system-context, data-flow, and deployment-sequence
diagrams. Each success criterion maps to its test, required data, environment,
expected result, and evidence location. Each ordered deployment identifies the
repository, artifact/version, environment, deployer, prerequisites, validation,
and rollback.

Changes to scope, success criteria, deployment order, or permissions require
renewed user agreement. Factual corrections can be recorded directly.

## Communication Agent

Factory includes a separate Communication Agent that works with the user while
the workflow progresses. Teaching runs alongside implementation; it does not
pause Factory. Quizzes are optional, and neither quiz completion nor answers
are an implementation gate. Existing approval and success-criteria gates remain.

When the spec is delivered, the agent translates its content into diagrams,
interactive quizzes, and learning visualizations. Explanations stay grounded in
the agreed spec and its current repository/deployment map. Deliver teaching
materials in chat. Repository tours and egg hunts are optional and are offered
only during implementation, not during grilling. Required spec diagrams remain
part of the delivered spec.

The Communication Agent is a separate dependency. Adding its role here does
not implement or invoke the agent, or change deployment and PR permissions.

## Alpha deployment coordination

Use the current Deployments/Alpha Usage thread in #data-internal as the
coordination source. Resolve the newest relevant thread and read its replies
before every Alpha deployment; a previous day's check is not current evidence.
Pause deployment when availability is occupied or unknown. Existing deployment
approval remains separate from availability. See the canonical deploy skill's
references/alpha-coordination.md for the full check.

The thread reference was verified read-only on November 24, 2026. No reservation,
release, or other Slack message was sent.

## Open decisions

- The Communication Agent's precise tool allowlist and implementation.

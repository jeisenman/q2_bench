# Grill Me with Docs

Use this procedure with [Spec](../spec/SKILL.md). Begin with the question
the user wants answered. If the purpose is unclear, resolve it before
considering implementation choices. Use the parallel Luna discovery pass
in Spec to establish the facts that can change the decision.

## Interview

- Ask one consequential question at a time. Start with the uncertainty
  that affects the most scope or risk. Explain what the answer changes.
- Use source evidence before asking the user for a fact. Offer concrete
  options when there is a real trade-off. Recommend the smallest option
  that meets the stated goal.
- Record the answer, its effect on the spec, and any new evidence needed.
  Keep accepted decisions separate from proposals. Reopen a decision only
  when new evidence conflicts with it.
- Stop asking when the written design is testable and the remaining unknowns
  are explicit release or execution checks. In education mode, use focused
  questions to check understanding. Otherwise, use questions to make
  decisions.

## Written spec

Use `docs/specs/RA-####-{descriptive_name}/spec.md` in qtwo_bench. Without a
ticket, use a descriptive directory under `docs/specs/`. Keep one
authoritative spec across repositories. Use the shared `GLOSSARY.md` when
the user agrees to a new domain definition.

Start the document with the question. Keep the answer, accepted behavior,
essential evidence, measurable acceptance checks, and open decisions
together. Include steps to re-create the baseline with the exact input,
environment, action, and expected result. Identify any step that remains
unrun or needs a different environment.

Include architecture, data flow, and diagrams when they clarify
the change. Link existing procedures instead of copying them. For a
deployment, name the artifact, environment, order, owner, rollback, and
observable production check. Treat a replay or backfill as a separate
selection when it has a different scope or risk.

Keep source facts, user decisions, and agent proposals distinct. For a
source that could not be verified, name the precise gap and its effect on
the next decision. Use [Ticket](../../actions/ticket/SKILL.md) for issue
intake when needed.

## When Alpha validation is in scope

Use the [test procedure](../../actions/test/procedure.md) and
[test-data plan](../../actions/test/references/test-data-plan.md). Choose
the smallest qualifying evidence for each criterion. Check the exact
client, datastore, path, partition, and expected output values. Label
synthetic coverage and unavailable live inputs. An approved isolated fixture
can cover behavior when natural test data is missing.

For a proposed fixture write or replacement, record the exact target,
affected writers, output isolation, version and restore checks, and scope
of authorization. Before starting a repeated implementation, review, or
retry loop, confirm the numeric objective and measurement, changed
behavior, component dependencies, and required connections with the user.
Record the iteration limits and stop conditions. Spec discovery is one pass.

## Review and handoff

Use the [spec review](../spec-review/procedure.md) for a separate readiness
check. Resolve factual gaps with evidence and give scope decisions to the
user one at a time. Present the concise spec for user acceptance before
implementation planning. Record the artifact, acceptance owner, and open
decisions in the [task record](../../actions/references/task-record.md).
Use [stage communication](../../actions/communications/SKILL.md) for the
handoff. Keep any deployment or data mutation within its authorized scope.

# Software development lifecycle

This directory defines the proposed SDLC workflow as independently callable
harness skills. The stage contracts are drafts. Their presence does not execute work or grant
permission for external actions.

## Layout

- [`factory/`](factory/SKILL.md) contains the existing Factory procedure.
- [`ticket-worktree/`](ticket-worktree/SKILL.md) contains ticket checkout setup.
- Stage folders live directly in this directory; see the stage roles below.
- `../actions/` contains reusable procedures for concrete tasks.

The factory coordinates ticket intake, repository and harness discovery,
grilling, specification, implementation with optional teaching, testing,
review, PR preparation, and completion notification. It calls existing skills
for capabilities that already have an owner. It must not copy their
procedures.

## Current boundaries

- The harness owns agent execution and iteration.
- Specs define observable behavior, measurable outcomes, dependencies,
  architecture, and before/after validation.
- Slack notification requires explicit user authorization before sending.
- PR filing and external actions remain gated by existing repository rules.
- Action contracts that need repository or service discovery record unknowns;
  they do not guess tool access or permissions.

See `AGENTS.md` for the workflow architecture and `../actions/README.md`
for the reusable action inventory.

## Stage roles

| Role | Contract |
| --- | --- |
| Factory | `factory/SKILL.md` coordinates the workflow and gates. |
| Ticket intake | `ticket/SKILL.md` gathers and maps Jira tickets. |
| Discovery | `discovery/SKILL.md` finds repository examples and harness procedures. |
| Grill with Docs | `grill-with-docs/SKILL.md` interviews the user and records decisions. |
| Spec review | `spec-review/SKILL.md` checks the spec against the agreed contract. |
| Implementation and learning | `implementation-learning/SKILL.md` coordinates code work and optional teaching. |
| Test | `test/SKILL.md` owns test-data planning and the bounded Alpha validation loop. |
| Code review | `code-review/SKILL.md` reviews the change and evidence. |
| PR | `file-pr/SKILL.md` prepares and files an authorized PR. |
| Communication | `communication/SKILL.md` provides progress and authorized completion notices. |

Every role is a draft contract. Concrete service operations belong in
`skills/actions/` or an existing canonical skill.

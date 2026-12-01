# Data engineering actions

Reusable procedures for concrete tasks. This group contains existing service skills and draft action contracts. Moving
a procedure here does not grant access or authorize external messages. Prefer an existing canonical skill
where one already owns the procedure.

| Action | Purpose |
| --- | --- |
| [ticket](ticket/SKILL.md) | Create, find, read, and maintain Jira tickets and their worktrees. |
| [discovery](discovery/SKILL.md) | Investigate a change, find repository examples, and locate harness procedures. |
| `resource-increment` | Locate the canonical procedure for adding or incrementing a resource. |
| `resource-sizing` | Locate and apply the approved sizing procedure with evidence. |
| `data-explorer-update` | Identify and update the relevant Data Explorer surface. |
| [Communications](communications/SKILL.md) | Report SERR stage outcomes and prepare authorized Slack notices. |

Each action reports required inputs, canonical owner, evidence, and unknowns.
Do not invent system procedures where the repository or connected service has
not established them.

## Existing service and engineering skills

- [benchmark-builder](benchmark-builder/SKILL.md)
- [check](check/SKILL.md)
- [dag-authorship](dag-authorship/SKILL.md)
- [deploy](deploy/SKILL.md)
- [k8s](k8s/SKILL.md)
- [lineage](lineage/SKILL.md)
- [prod-support](prod-support/SKILL.md)
- [data-platforms](data-platforms/SKILL.md)
- [resource-discovery](resource-discovery/SKILL.md)
- [test](test/SKILL.md)
- [upgrade-dependencies](upgrade-dependencies/SKILL.md)

`dep/` is an ignored local production deployment bundle; see SETUP.md.

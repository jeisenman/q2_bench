# Data engineering actions

Reusable procedures for concrete tasks. This group contains existing service skills and draft action contracts. Moving
a procedure here does not grant access or authorize external messages. Prefer an existing canonical skill
where one already owns the procedure.

| Action | Purpose |
| --- | --- |
| `jira-intake` | Read and summarize a Jira ticket with evidence. |
| `repository-examples` | Find analogous code, tests, and documentation. |
| `harness-discovery` | Find harness instructions for common engineering actions. |
| `resource-increment` | Locate the canonical procedure for adding or incrementing a resource. |
| `resource-sizing` | Locate and apply the approved sizing procedure with evidence. |
| `data-explorer-update` | Identify and update the relevant Data Explorer surface. |
| `slack-notify` | Prepare or send an authorized completion notice. |

Each action reports required inputs, canonical owner, evidence, and unknowns.
Do not invent system procedures where the repository or connected service has
not established them.

## Existing service and engineering skills

- [benchmark-builder](benchmark-builder/SKILL.md)
- [check](check/SKILL.md)
- [code-test](code-test/SKILL.md)
- [dag-authorship](dag-authorship/SKILL.md)
- [deploy](deploy/SKILL.md)
- [explain-lineage](explain-lineage/SKILL.md)
- [lineage-impact](lineage-impact/SKILL.md)
- [lineage-review](lineage-review/SKILL.md)
- [prod-support](prod-support/SKILL.md)
- [prodscreen](prodscreen/SKILL.md)
- [data-platforms](data-platforms/SKILL.md)
- [resource-discovery](resource-discovery/SKILL.md)
- [review-definitions](review-definitions/SKILL.md)
- [suggest-definition](suggest-definition/SKILL.md)
- [upgrade-dependencies](upgrade-dependencies/SKILL.md)

`dep/` is an ignored local production deployment bundle; see SETUP.md.

# SERR software development lifecycle

| Stage | Entry point | Result |
| --- | --- | --- |
| Spec | [Spec](spec/SKILL.md) | Agreed measurable behavior and selected evidence. |
| Execute | [Execute](execute/SKILL.md) | Implementation and verification evidence. |
| Review | [Review](review/SKILL.md) | Findings and the user's final decision. |
| Reflect | [Reflect](reflect/SKILL.md) | Corrections, reusable memory, and proposed harness changes. |

Use any stage independently when its prerequisites are available. The stages
share a [task record](../resources/actions/references/task-record.md) and the
[stage communication procedure](../resources/actions/communications/SKILL.md).
The harness handles invocation and iteration.

| Workflow | Supporting procedures |
| --- | --- |
| Define scope | [Ticket](../resources/actions/ticket/SKILL.md), [Discovery](../resources/actions/discovery/SKILL.md), [interview](grill-with-docs/procedure.md), [lookups](../resources/actions/references/lookups.md), [spec review](spec-review/procedure.md) |
| Implement and verify | [Ticket worktree](../resources/actions/ticket/references/worktree.md), [testing and Alpha validation](../resources/actions/test/procedure.md), [test data](../resources/actions/test/references/test-data-plan.md), [implementation learning](implementation-learning/procedure.md) |
| Review and file | [Code review](../resources/actions/code-review/procedure.md), [file a PR](../resources/actions/file-pr/procedure.md) |

See the [Slack rules](../resources/actions/communications/references/slack.md) for communication and the
[resources index](../resources/README.md) for service skills and model roles.

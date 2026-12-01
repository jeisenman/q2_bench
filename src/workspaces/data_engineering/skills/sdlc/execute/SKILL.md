---
name: serr-execute
description: Implement an accepted data-engineering spec, run agreed checks, and support optional learning.
---

# Execute

Use the [SERR model roles](../../resources/model-roles.md) when assigning work.

After each numbered step, including a blocked step, invoke the
[stage communication procedure](../../resources/actions/communications/SKILL.md)
before continuing. Report the step outcome and next action.

1. Use the accepted Spec and its task record. Follow repository instructions
   for the checkout, implementation, and tests. Use the
   [checkout procedure](../../resources/actions/ticket/references/worktree.md) if the user requests
   an isolated worktree and repository policy permits it.
2. Implement the smallest change that meets the acceptance criteria. Qualify
   test data and execute the agreed baseline, candidate, and regression checks.
   Use [test and Alpha validation](../test/procedure.md) when applicable.
3. Before starting any repeated cycle, confirm with the user the numeric goal
   and measurement, the behavior to change, the parts and dependencies, and the
   required tools and services. Agree on the iteration limit and stop conditions.
   Obtain the applicable external authorization before deployment or remote writes.
   For material scope changes, return to [Spec](../spec/SKILL.md).
4. Offer concise architecture explanations or focused learning prompts when
   requested. Use the [learning procedure](../implementation-learning/procedure.md).
5. Update the [task record](../references/task-record.md) after each authorized
   attempt. Hand changed code, evidence for each criterion, and remaining risks
   to [Review](../review/SKILL.md). Use the [Slack rules](../../resources/actions/communications/references/slack.md).


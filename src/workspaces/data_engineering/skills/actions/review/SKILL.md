---
name: serr-review
description: Inspect a data-engineering change and its evidence, then hand it to the user for final review.
---

# Review

Use the [SERR model roles](../../resources/model-roles.md) when assigning work.

After each numbered step, including a blocked step, invoke the
[stage communication procedure](../../resources/actions/communications/SKILL.md)
before continuing. Report the step outcome and next action.

1. Compare the current diff and evidence with the accepted spec. Use the
   [code review procedure](../code-review/procedure.md) to select relevant
   repository checks, identify defects, and examine regressions.
2. Record findings with source links, the status of each criterion, missing
   evidence, and deployment or rollback risks in the
   [task record](../references/task-record.md). Return required fixes to
   Execute. Return changes to the agreement to Spec.
3. Give the user the diff, evidence, risks, and decision needed in the
   authorized Slack task thread. Record the user's final decision.
4. Use the [PR procedure](../file-pr/procedure.md) after the required checks
   pass and the user authorizes the applicable push and PR filing. Pass the
   result and final decision to [Reflect](../reflect/SKILL.md).

Use the [Slack rules](../../resources/actions/communications/references/slack.md).


---
name: communications
description: Report SERR stage outcomes and handoffs, and draft or send authorized Slack task updates and completion notices.
---

# SERR stage communication

For a requested Slack completion notice, use the
[Slack completion procedure](references/slack.md#completion-notices).

After each numbered step in every SERR stage, update the task record and invoke
this procedure before continuing. Do this after a completed, blocked, or
interrupted step. State the message purpose, the step outcome, and the next
action. Include any approval needed, blocker, or pending decision. At the end
of a stage, summarize the stage result and handoff. Keep each message concise
and link only to evidence the audience can access.

Use the task's authorized Slack thread when the user has authorized that
destination and action. Follow the [Slack procedure](references/slack.md) and validate the
thread before sending. Do not send a message when authorization is absent. In
that case, report the same stage update in the local chat and identify any
approval or blocker that remains.

| Stage | Purpose and outcome to report | Next action |
| --- | --- | --- |
| Spec | Agreed objective, criteria, scope, evidence, and open decisions | Request user agreement or hand off the accepted spec to Execute |
| Execute | Changed behavior, checks completed, evidence, and remaining risks | Hand off to Review or return to Spec if scope changed |
| Review | Findings, criterion status, missing evidence, and decision needed | Return fixes to Execute or request the user's final decision |
| Reflect | Corrections, retained lessons, and proposed harness changes | Close the task or present any separately authorized follow-up |

For intermediate steps, report the current step's result and the next numbered
step. If a step is blocked, state the blocker and the action or approval needed.

Never include credentials, raw production payloads, private reasoning, or
internal execution metadata.

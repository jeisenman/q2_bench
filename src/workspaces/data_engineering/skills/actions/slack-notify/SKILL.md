---
name: de-action-slack-notify
type: action
description: Prepare or send an SDLC completion notice to Slack when authorized.
when_to_invoke: At completion when the user requests Slack notification.
---

# Slack notification action

Draft contract. Prepare a concise message with outcome, PR link if available,
verification status, and remaining blockers. Confirm the destination and
authorization before sending. Do not include internal run IDs, trace IDs, agent
digests, or retained metric names and values. If sending is not authorized,
return the draft without sending.

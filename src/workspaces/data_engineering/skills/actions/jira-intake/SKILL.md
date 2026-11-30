---
name: de-action-jira-intake
type: action
description: Read a Jira ticket and return its requirements with source evidence.
when_to_invoke: When a workflow needs ticket facts.
---

# Jira intake action

Draft contract. Read the requested ticket through the connected Jira tool.
Return key, title, status, acceptance criteria, linked issues, and relevant
comments with source links. Separate explicit requirements from interpretation.
Report access failures and missing acceptance criteria. Do not edit the ticket.

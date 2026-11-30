---
name: sdlc-ticket-intake
type: workflow
description: Collect and map Jira ticket requirements for an SDLC run.
when_to_invoke: At the start of a ticket-based SDLC workflow.
---

# Ticket intake

Draft role contract. Use the Jira action in `skills/actions/` when connected.
Record ticket keys, title, acceptance criteria, dependencies, linked work,
status, and source links. Separate ticket facts from assumptions. Map each
ticket to its repository and affected components. Report inaccessible tickets
or conflicts; do not invent missing requirements.

Output: a concise ticket map and unresolved questions for Grill with Docs.


## Creating Ticket

If prompted, you show also create ticket with a:
- Name: Should be short name of less than 7 words
- Parent: look for context clues within the board as to see if it belongs to maintenance, small stories, or other categories
- Two Sentence Description: should follow format of -- "We have {describe problem}. This ticket will accomplish ___. We are going to verify in [url1, url2, etc]"
- Assign Point Value
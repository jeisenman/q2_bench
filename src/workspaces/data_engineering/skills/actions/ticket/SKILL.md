---
name: ticket
description: Create, read, search, update, transition, or delete Jira tickets and prepare a ticket worktree. Verify the Jira site, issue, and destination before changes.
---

# Ticket

Identify the operation and exact Jira site from the request. Resolve the site
against the connected resources. Match the issue key to that site before a
write. If the site or issue is ambiguous, ask for the missing detail. If the
site is inaccessible, identify the required connection and stop that operation.

Use the current connector schema. Rovo Jira provides project and issue type
metadata, issue search and reads, creation, edits, comments, and transitions.
The Jira connector also provides issue search, reads, comments, and changelog
reads. Use Teamwork Graph when needed to find relationships among tickets,
people, sprints, repositories, and pull requests.

## Look up or search

- For an exact key or URL, read the issue on its verified site. Fetch comments,
  links, or history when relevant.
- For a search, use Jira Query Language (JQL) scoped to the known project,
  board filter, sprint, or other request criteria. Use pagination as needed.
  When several results could match, show candidates with links and ask which
  issue to use before changing one.
- For Spec intake, return the key, title, status, acceptance criteria,
  dependencies, linked work, relevant comments, affected repositories and
  components, and source links. Distinguish ticket facts from assumptions.
  Report access failures, missing criteria, and conflicting evidence. Give
  Grill with Docs a concise ticket map and unresolved questions.

## Create

1. Require the explicit destination board URL, or the site hostname, project
   key, and board ID. Verify the site with accessible Atlassian resources and
   the project with visible Jira projects. Check issue types, required fields,
   and whether the project permits creation. Stop if the destination is
   ambiguous or inaccessible.
2. Check comparable tickets in that project and board for the requested
   issue type, parent, sprint, points, labels, and project-specific fields.
   Use the matching convention when the request or board evidence supports it.
   Board placement depends on the board filter and any requested sprint.
   Resolve the active sprint when requested and set its field explicitly.
3. Use a summary of six words or fewer unless the user supplies one. Describe
   the problem and expected outcome in two concise sentences and include
   verification evidence links when available. Choose or propose the parent
   category and point value from the user's direction or board evidence.
   Include acceptance criteria when useful. Preserve the requested scope.
4. Create one issue unless the user requests more. Apply the requested fields,
   including issue type, parent, assignee, points, sprint, labels, and status.
   Use valid transitions if the desired status requires them. If the create
   response is uncertain, look for the new issue before trying again.
5. Read the issue back. Return its key and link, verified project and
   board/sprint placement, parent, assignee, points, and status. State which
   requested values remain unverified. If the issue landed in the wrong
   destination, report the mismatch and ask before taking corrective action.

## Update

1. Read the exact issue and relevant current fields. Resolve account IDs,
   project-specific fields, and permitted transitions when applicable.
2. Apply the requested field edits, assignment, or comment using the
   corresponding operation. Use the issue's available workflow transitions
   for status changes. If a step fails after an earlier write, report the
   applied changes and identify the failed step before any retry.
3. Read the issue back and verify the requested result. Report its key and
   link with the fields or status verified.

## Delete

1. Read the exact issue and check its identity, project, and affected
   subtasks. Confirm permanent deletion of that issue with the user before
   performing it unless they already confirmed the exact target and scope.
2. The current Jira and Rovo connectors expose no issue deletion tool. Check
   the available tools when requested. If deletion is unavailable through a
   connector, use the authorized Jira UI only if it offers Delete for the
   confirmed issue and account. If no supported path is available, report
   the blocker. Use a workflow transition only if the user chooses it.
3. After deletion, verify the result with Jira's confirmation and an exact
   issue lookup when access allows. A failed lookup alone does not prove
   deletion. Report the verified result or the remaining uncertainty.

## Prepare a ticket worktree

Use the checkout procedure when the user requests a ticket worktree and the
repository permits it. [Ticket worktree procedure](references/worktree.md)

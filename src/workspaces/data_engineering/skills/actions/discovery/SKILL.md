---
name: discovery
description: Investigate data-engineering problems, find comparable repository examples, or locate documented harness actions. Use for read-only evidence before drafting a spec or selecting an existing procedure.
---

# Discovery

Select the smallest investigation that answers the question. For a problem
investigation or evidence handoff to Spec, follow the
[discovery procedure](procedure.md). For a focused lookup, use the applicable
instructions below. Report the limits of the available evidence.

## Find repository examples

Search the named repository for nearby code, tests, documentation, and prior
changes that match the requested behavior. Scope searches with `rg`, and use
`git log -- <path>` and `git show <commit>:<path>` when prior changes matter.
Return the relevant paths, source revision, why each example applies, and
differences that could affect reuse. Check that the example is current and
fits the requested behavior. Tests establish intended coverage. Use runtime
evidence for claims about actual execution.

## Find a harness procedure

Search the repository's checked-in harness instructions, skill sources, and
indexes for the requested action. Include resource increments, sizing, and
Data Explorer updates when relevant. Return the canonical instruction path,
supported harnesses, required inputs, and relevant tool or permission
boundaries. Report missing or conflicting guidance. Stop after locating and
evaluating the procedure.

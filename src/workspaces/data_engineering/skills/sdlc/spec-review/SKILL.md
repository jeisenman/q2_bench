---
name: sdlc-spec-review
type: workflow
description: Review an SDLC specification for completeness and verifiable outcomes.
when_to_invoke: After grilling and before implementation.
---

# Spec review

Draft role contract. Compare the spec with accepted user decisions and source
evidence. Check that it names behavior, numeric or otherwise measurable
success, dependencies, connected resources, architecture, examples, style,
risks, and before/after checks. For data engineering, assess job execution,
data flow, lineage coherence, and formal-lineage cost when applicable. Identify
gaps as blocking or non-blocking. Return findings for user resolution; do not
silently change scope or approve the spec on the user's behalf.

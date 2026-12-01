---
name: skill-maintenance
description: Audit and repair Codex skills when instructions, references, tools, checks, or feedback may be stale or incomplete.
---

# Skill Maintenance

Audit the requested skill or skill set, then repair clear local defects. Keep
the review scoped to the selected skill paths. Do not rewrite unrelated skills
or change global Codex settings.

## Audit

1. Identify the skill root, invocation path, owners, and any stated freshness
   or validation requirements. Read the full `SKILL.md` and referenced files.
2. Check whether the skill includes the latest available feedback. Inspect
   relevant local PR/review notes and recent repository history. Use connected
   review sources only when available and in scope. Record the newest feedback
   date and source. If access or dates are missing, mark freshness unknown.
3. Check that time-sensitive instructions still match current repository
   instructions, supported tool names, command syntax, service behavior, and
   stated permissions. Recheck claims with authoritative current sources.
4. Resolve every local link, referenced script, template, asset, and required
   configuration file. Check named skills and tools against the available
   inventory. Run read-only existence or validation checks where possible.
5. Check sanitization: no credentials, tokens, personal data, customer payloads,
   or sensitive run identifiers in skill content, examples, logs, and output
   templates. Keep required internal evidence out of human-facing material.
6. Check that automated checks named by the skill exist and are actually
   automated. Find their latest successful run evidence and revision. A file
   timestamp or passing local command is not proof of a recent CI run. Record
   `unknown` when the system has no retained run evidence or is unavailable.

## Repair and report

When the user asks for repair, fix clear stale links, names, commands, unsafe
examples, missing required instructions, or invalid skill metadata. Preserve
the skill's intended scope and authorization boundaries. Do not invent a check,
feedback source, credential, or successful run. Do not silently remove a
reference whose replacement is uncertain; report it as blocked.

Validate changed skill files with the Skill Creator validator when available.
Review the final diff and report:

- skills and files reviewed or changed;
- latest feedback and automated-check evidence, with dates/revisions when known;
- broken references, missing tools, sanitization issues, and repairs;
- checks that are unavailable or whose freshness remains unknown.

Read-only audits need no permission. Do not publish, send messages, change
external systems, or run deployments as part of skill maintenance.

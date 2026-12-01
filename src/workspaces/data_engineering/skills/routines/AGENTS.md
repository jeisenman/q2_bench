# Routine skill architecture

Routine skills define model-directed work for an accepted recurring task.
The Codex native scheduler owns timing and execution. These files do not create
a second scheduler or authorize an unrequested loop.

Each routine owns its `SKILL.md` and evidence references. Resource actions remain
under `src/workspaces/data_engineering/skills/resources/actions/`.
Harness discovery links and plugin wrappers point to the canonical routine.

Before enabling a routine, confirm its measurable objective, behavior,
components, dependencies, connector scope, and retained action authorization.
Use private local state for exact evidence and recovery identities. Human output
must use plain-language status and omit internal execution metadata.

After an edit, check linked paths and skill frontmatter. Run the repository
quality command. Verify native scheduler integration separately from provider
execution; a successful registration does not prove that a routine ran.

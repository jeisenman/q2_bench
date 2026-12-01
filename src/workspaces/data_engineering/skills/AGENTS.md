# Skill source architecture

## Layout

`sdlc/` owns the four SERR stage entry points, shared procedures and references,
and their index and architecture instructions. `resources/actions/` owns
reusable engineering and service skills. Keep each resource bundle intact
when moving it. Harness entry paths link to canonical stage sources.
`routines/` owns the daily career and production-support skills. Codex native
schedules invoke these sources through harness links or plugin wrappers.
Routine installation does not enable a schedule or grant action authorization.

## Dependencies

Skills use the harness and connected tools. They do not create an agent runtime.
Resolve canonical skills and current tool schemas before use. SERR has one symlink per stage in each harness. Local production deployment bundles stay ignored.

## Change workflow

Update source paths, relative links, setup instructions, and policy checks when
moving bundles. Keep stage paths aligned with the plugin catalog. Run repository
quality checks. A directory move does not invoke a skill, authorize a loop, or
grant deployment or messaging permission.

# Skill source architecture

## Layout

`sdlc/` owns lifecycle coordination, ticket setup, and draft stage contracts.
`actions/` owns reusable engineering and service procedures, including their
references, scripts, assets, and existing skill manifests. Keep each bundle
intact when moving it. Flat harness installation paths retain the skill names.

## Dependencies

Skills use the harness and connected tools. They do not create an agent runtime.
Resolve canonical skills and current tool schemas before use. Draft contracts
are not automatically installed. Local production deployment bundles stay ignored.

## Change workflow

Update source paths, relative links, setup instructions, and policy checks when
moving bundles. Preserve existing installation names and behavior. Run repository
quality checks. A directory move does not invoke a skill, authorize a loop, or
grant deployment or messaging permission.

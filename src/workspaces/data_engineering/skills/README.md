# Data-engineering skills

The workspace owns skill source in two groups:

- [`sdlc/`](sdlc/README.md): ticket setup, Factory, and development stage contracts.
- [`actions/`](actions/README.md): reusable engineering and service procedures.

Keep one canonical source for each skill. Skill names and flat installation
paths under `.codex/skills/` and `.claude/skills/` do not change with this layout.
The retained harness copies are not the canonical source. Draft contracts remain
uninstalled; moving a skill does not invoke it or grant additional permissions.

See [SETUP.md](../../../../SETUP.md) for supported setup commands. The former
`sync-skills` command is no longer supported; do not use it to publish changes.

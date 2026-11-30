---
name: ticket-worktree
description: Create or safely reuse an isolated Git worktree for a factory ticket under the owning repository's .worktrees directory. Use for ticket checkout setup and verification, not broad repository cleanup.
---

# Ticket worktree

Use `~/ra/<repository>/.worktrees/<ticket-key>`, for example
`~/ra/di-pipelines/.worktrees/RA-1234`. A ticket has a separate Codex chat
and checkout. Creating a checkout does not start a development loop or
authorize deployment, commit, push, or PR filing.

## Resolve the request

- Resolve the owning repository from the ticket and user-confirmed scope.
- Read its instructions and identify its primary checkout, current worktrees,
  local branches, default remote branch, and dirty state.
- Require a real ticket key matching `^[A-Z][A-Z0-9]*-[0-9]+$`.
  Never use the literal example `RA-###` as a directory or branch.
- Resolve the base branch from the repository and ticket scope. Do not guess
  `main` versus `master`, or silently base work on unrelated local changes.
- Use a `codex/<ticket-key>` branch unless the user or repository specifies
  another convention. Explicit ticket-worktree requests permit creating the
  required isolated branch; keep the primary checkout on its existing branch.

## Reuse or create

Inspect before mutation:

```bash
git -C <repository> worktree list --porcelain
git -C <repository> status --porcelain
git -C <repository> branch --list <branch>
```

If the exact path is already a registered worktree for the expected
repository and branch, reuse it after checking its state. Preserve dirty
work and report it. If the branch is checked out elsewhere, the path belongs
to another checkout, or an unregistered directory occupies the destination,
stop and show the conflict. Never delete or reset it to make room.

Keep `/.worktrees/` ignored locally, using the primary repository's
`info/exclude` file resolved through Git. Preserve existing exclusion entries;
do not overwrite that file or change tracked ignore rules silently.

After verifying the base and destination, use:

```bash
git -C <repository> worktree add -b <branch> <ticket-path> <verified-base>
```

If the branch already exists and is available, omit `-b` and attach the
existing branch after confirming it belongs to this ticket. Do not create
alternate branch suffixes to bypass an ownership conflict.

Verify the resulting repository identity, branch, path, clean initial state,
and registration. Keep all ticket edits and commands scoped to that checkout.
Record its path and branch in the ticket's decision spec without secrets.

## Factory handoff

Grill with docs in the ticket checkout. Record scope, measurable success
criteria, dependencies, resources, Alpha permission, and loop limits before
execution. Finish with real connection preflight; a user override may permit
mocks but cannot replace required real validation for PR filing.

Pin the plugin version for the ticket. Only explicit upgrades change it.
An upgrade reruns all required validation and preserves deployment attempts
already used. Follow the deploy skill for the default five-cycle limit and
the Slack Alpha availability check before each deployment attempt.

## Cleanup boundary

Remove old worktrees or untracked files that have existed for longer than a day.
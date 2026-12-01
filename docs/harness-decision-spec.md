# Harness platform decision spec

> The [SERR lifecycle](../src/workspaces/data_engineering/skills/sdlc/README.md)
> supersedes this document's Factory workflow and command proposals.

Status: design in progress. Updated November 24, 2026.

This document records the user's accepted design decisions as grilling
continues. It is the repository's decision record, not a claim that the
application implements every decision. Update it after each accepted answer.
Keep unresolved questions separate. Preserve superseded decisions in Git
history and explain material changes in the replacement decision.

## Objective and first acceptance milestone

Build a single-user localhost application for editing and operating a Data
Engineering plugin and its software factory. Both flows are required for the
first release:

- Edit a tool or skill, pass release checks, create one compatible plugin
  version, and distribute it with per-repository conflict handling.
- Take a ticket through documentation-backed grilling, real connection
  preflight, coding, testing, review, and PR filing after all agreed success
  criteria pass.

The concrete acceptance ticket and its measured outcomes are not selected.
This design interview does not authorize starting a development loop.

## Application tabs

The tabs appear in this order:

1. **Configuration**: view and edit local configuration. Secret values appear
   as password dots and can be revealed or replaced. Changes remain drafts
   until Apply. Apply saves the values, restarts the affected MCP server,
   and checks the endpoint. Keep new values on failure and show the failed
   endpoint check in Integration; do not silently restore old values.
2. **Integration**: show each connection's environment, status, check scope,
   and failure evidence. Distinguish saved results from live checks and
   connection access from dataset or operation permissions. A background
   process refreshes connection status. Expose each status and last-refreshed
   timestamp through the CLI as explicit values and display them in the app.
3. **Harness**: show tools first, including their code and descriptions of
   when to call them, then skills. Tools and skills are editable. Edits remain
   drafts until Apply, with a Git diff shown before saving repository changes.

## Configuration and secrets

Use one machine-local `.env` store. Do not use Keychain for this design.
Distributed plugin copies contain configuration names and references only;
they must not contain actual secret values. No secret values belong in this
spec, decision history, Git commits, tool descriptions, or distributed files.

Import of existing configuration values is approved. The destination `.env`
path and the protocol for revealing and replacing individual values are
not yet defined; import must not overwrite existing values silently.

## CLI, tools, skills, and sandbox

- The platform includes CLI entry points, tools exposed through MCP, and
  skills that call those tools.
- Each tool has an interface shared by its real and mock implementations.
- Each skill declares its allowed tools. The agent selects among those
  tools using their descriptions.
- Sandbox mode forces all tool calls to mocks. It cannot reach real endpoints.
- Real resources are available for investigation and validation outside
  sandbox. Alpha deployment requires retained user approval. This is not
  blanket authorization for unrelated mutations or production deployments.
- Plugin CLI/MCP builds and mock contract tests must pass before distribution.

The current repository keeps production SDK and MCP code in Go, provider
access behind typed ports/adapters, and the agent loop in Codex or Claude.
See [architecture](architecture.md) and [repository instructions](../AGENTS.md).

## Plugin installation and distribution

The first plugin is Data Engineering. It is an installable bundle containing
configuration schema, CLI/MCP tools, real implementations, mocks, and skills.
Keep the declarative plugin definitions in this repository. Load the plugin
from a local folder first so it can be edited and tested in the app.

Use one version for the entire bundle so the parts stay compatible. Distribute
versioned copies. For the initial application, distribution is limited to this
repository folder; this supersedes the earlier all-repositories rollout.
New releases distribute immediately when automatic distribution is enabled. Manual distribution is
available to other users; this user's default is automatic distribution.

Apply on a tool or skill runs the required release checks. If they pass,
create a new compatible plugin version and distribute it automatically under
this user's distribution setting. There is no separate Release action. Failed
checks must not create or distribute a release. Keep failed changes as drafts
and leave the previous plugin version installed. Configuration-secret Apply
continues to follow the separate save, restart, and endpoint-check behavior.

If a target has local edits, pause that repository and display the conflicting
diff. Ask the user to accept the overwrite or keep the local edit. Do not
overwrite without explicit acceptance. Continue distributing to clean targets;
one conflict must not block the others. Show pending conflicts for review.
If overwrite is denied, retain that repository's previous plugin version and
local edits. Do not partially install the new release into that repository.

Running tickets remain on their selected plugin version until the user
explicitly upgrades them, even when a newer version has been distributed.
After an explicit upgrade, rerun all required ticket validation, including
the connection preflight. Retain previous results as history; they do not
satisfy required validation for the upgraded ticket. PR filing remains blocked
until the required validation passes with the new plugin version.
An upgrade does not reset the deployment cycle count. A ticket that used four
of its five cycles has one remaining after the upgrade unless the user
explicitly raises the limit.

## Software factory

The factory is an optional orchestrator for specifying and completing a
ticket. Every component skill must also remain directly invocable; it does
not require a factory session. Shared execution and permission rules apply
in both routes, so standalone invocation cannot bypass validation or reset
a ticket's deployment count.

The application command design includes
`/factory complete ticket RA-1234`: resolve the ticket, grill with docs if
needed, and continue through the agreed completion workflow. The requested
`RA-####` notation is a placeholder, not an executable ticket key.
**Proposed companion command:** `/factory spec ticket RA-1234`, which ends
after the agreed specification and connection preflight without coding.
These are application command contracts; the current dashboard has no slash
command parser. The repository's [SERR lifecycle](../src/workspaces/data_engineering/skills/sdlc/README.md)
defines the orchestration procedure.

The agreed flow is:

```text
Ticket -> grilling with docs -> code <-> test <-> review -> PR
```

Each ticket has its own Codex chat. The application tracks the work while
Codex drives execution. After scope, success criteria, dependencies, resources,
and loop limits are agreed, continue to PR filing unless blocked by a required
permission, failed check, occupied resource, or agreed stop condition.

An agent must review code before any push, and the user declares when to
push. Changes to agreed success criteria after coding begins require explicit
user agreement and new validation for affected criteria.

PR filing is performed by an editable PR-filing agent. Its instructions and
ticket-specific evidence can be edited in the platform, but it must enforce
the requirement that every agreed success criterion passes. Acceptance work
depends on the ticket; do not impose one fixed validation recipe on all PRs.

Each ticket also has its own Git worktree under the owning repository:
`~/ra/<repository>/.worktrees/<ticket-key>`, for example
`~/ra/di-pipelines/.worktrees/RA-1234`. A dedicated worktree skill will own
creation, safe reuse, and lifecycle checks; see the
[ticket worktree procedure](../src/workspaces/data_engineering/skills/resources/actions/ticket/references/worktree.md).
This is an explicit design choice
for factory ticket isolation; the current design session stays on its branch.

### Grilling with docs and the continual spec

Use the documentation pattern in
[grill-with-docs](https://github.com/mattpocock/skills/blob/main/skills/engineering/grill-with-docs/SKILL.md),
which combines an interview with domain modeling. Maintain the
[glossary](../GLOSSARY.md) as terms are resolved. Record substantial
architectural trade-offs in `docs/adr/`; keep routine decisions in this spec.
The first ADR records [whole-bundle versioning and running-ticket pinning](adr/0001-version-plugin-as-one-bundle.md).
Continue one focused question at a time, as requested for this project.

Read the ticket, repository instructions, relevant code, and supporting docs
before asking questions that those sources can answer. Ask one focused question
at a time and cite supporting sources. Record accepted decisions, dependencies,
open questions, and measurable success criteria in a document in the ticket's
repository. Keep that document current throughout the interview. GitHub is
the publication destination. The user declares when to push; accepted answers,
Apply, and automatic local plugin distribution do not independently authorize
a GitHub push.

Both the user and agent assess readiness to proceed. The user may override
the agent's recommendation. Filing a PR always requires every agreed success
criterion to pass; the override cannot bypass that requirement. Required
checks depend on the change and can include Databricks integration testing,
Alpha deployment, or container builds.

The last required grilling step is a real connection integration check for
every service needed to make and test the change. Check the intended resource,
not only the presence of configuration or a cached login. If a required
connection fails, pause coding and fix the connection first. The user may
override this pause and continue using mocks. Mock results do not satisfy
success criteria that require real integration evidence.

### Alpha permission and cycle limit

Ask during grilling:

> Do you approve deploying to Alpha? Or should I postpone to when code is stable?

Once approved, the user may request repeated deployments within the agreed
ticket scope without separate approval for each iteration. The default limit
is **5 deployment cycles per ticket**. One cycle means **deploy to Alpha,
validate, and review**. Every Alpha deployment attempt counts, including a
failed deployment that never reaches validation or review. Coding and local
tests do not count. If criteria remain unmet at the limit, pause and report
the remaining work.

Before every deployment, check the current daily Deployments/Alpha Usage
thread in Slack's `#data-internal`. Do not deploy over another user's work.
Unknown availability is not proof that Alpha is free. See the maintained
[deployment procedure](../src/workspaces/data_engineering/skills/resources/actions/deploy/SKILL.md)
and [coordination rules](../src/workspaces/data_engineering/skills/resources/actions/deploy/references/alpha-coordination.md).
Deployment approval does not authorize sending Slack messages.

## Evidence and present implementation

- The [three-tab localhost scaffold](harness-mockup.md) previews Configuration,
  Integration, and Harness with in-memory sample data. The full platform and
  factory execution are not built. The original connection-only mock remains
  in `outputs/connections-dashboard/`.
- [Connection guidance](connections.md) distinguishes configured targets from
  authenticated reads and explains the isolated kubeconfig setup.
- Storage mappings in the mock use `di-scheduling/Deployment/ContxMetadata`
  datastore definitions. Storage has Alpha, staging, and production
  environments, with US and Canada production accounts. Client/shared group
  resolution is required before choosing a datastore for a specific workload.
- A [retained integration test](../src/workspaces/data_engineering/investigations/us_ca_connections_2026_11_24/AGENTS.md)
  verifies US-default to Canada resource access without changing the normal
  kubeconfig.

## Open decisions

1. Secret store location: which machine-local `.env` path should the app use?
2. Background connection check interval and timeout, and when a previous
   status becomes stale. Background results do not replace required fresh
   ticket preflight checks.
3. Whether the required pre-push review must use an agent independent of the
   coding agent; pre-push agent review itself is required.
4. Acceptance work: which ticket and measurable application checks prove
    both platform editing/distribution and the factory-through-PR flow?

## Workspace cleanup request

The user requested an audit and removal of current worktrees and untracked
files across repositories under `~/ra/`, with re-cloning as an option. This
cleanup scope is separate from the initial local-only plugin distribution.
Inventory local edits, untracked work, local-only commits, and worktree owners
before removing anything. Show concrete deletion candidates and resolve
preservation needs first. Re-cloning is not a backup and cannot recover
uncommitted files or commits absent from remotes.

The user explicitly chose to preserve ongoing platform work during cleanup,
including the decision documents, dashboard, integration test, and skill edits.
The approved cleanup completed on November 24, 2026: 55 linked worktrees were
removed, all 60 primary checkouts and local branch references were preserved,
and older reports and ignored worktree content were backed up outside `~/ra/`.
See the [cleanup record](workspace-cleanup-plan.md).

These questions are not accepted decisions. Ordinary manifest and file-layout
details can be proposed during implementation within the agreed architecture.

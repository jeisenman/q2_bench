# DE Harness application spec

> The [SERR lifecycle](../src/workspaces/data_engineering/skills/sdlc/README.md)
> supersedes this document's Factory workflow and command proposals.

Status: draft for review. November 24, 2026.

The [decision spec](harness-decision-spec.md) records accepted user choices.
This document turns those choices into proposed application behavior and
acceptance checks. Items marked **Proposed** need review; they are not already
implemented. The [localhost scaffold](harness-mockup.md) previews the three
tabs with in-memory sample data; it does not execute the factory or real tools.

## Outcome and scope

Build a single-user localhost application with three consecutive tabs:
**Configuration, Integration, Harness**. The application edits and operates
one locally maintained Data Engineering plugin and its software factory.

The first release must demonstrate both flows:

1. Edit a tool or skill, review its diff, Apply, pass release checks, create a
   compatible plugin version, and distribute it to the configured target.
2. Take a ticket through documentation-backed grilling, connection checks,
   code, tests, review, and PR filing after every required success criterion passes.

Initial distribution targets this repository only. Wider distribution under
`~/ra/` is a future setting, not permission to install into every repository now.
No configuration change, plugin Apply, or factory state authorizes a GitHub
push. The user declares when to push, and code needs agent review first.

## Architecture

Keep the agent loop in Codex or Claude. Use typed Go services for application
state, execution policy, provider access, and MCP boundaries. Preserve the
existing narrow Python boundary for Databricks SDK operations and notebooks.

```mermaid
flowchart TB
    UI[Local browser: Configuration / Integration / Harness]
    CLI[Go CLI]
    API[Loopback Go application service]
    State[Local state and decision documents]
    Secrets[One machine-local .env]
    Plugin[Versioned DE plugin registry]
    Worker[Background connection worker]
    Router[Typed tool router and execution policy]
    MCP[Go MCP exposure]
    Real[Real adapters and direct provider CLIs]
    Mock[Mock adapters in isolated executor]
    Host[Codex host adapter: ticket chat and agent execution]
    UI --> API
    CLI --> API
    API --> State
    API --> Secrets
    API --> Plugin
    API --> Worker
    API --> Host
    Worker --> Router
    MCP --> Router
    Host --> Router
    Router --> Real
    Router --> Mock
```

Direct provider CLIs are adapter dependencies. Go CLI and Go MCP use the same
contracts and policy; they must not implement separate routing or permissions.
Pure decision logic stays independent of HTTP, provider SDKs, and UI code.

**Proposed layout:** `cmd/de-harness/` for the local server and CLI;
focused top-level Go packages for configuration, connections, registry,
releases, factory state, and host integration; `web/harness/` for UI assets;
`plugins/data-engineering/` for declarative definitions referencing Go code.
Reuse existing adapters, ports, MCP registration, and workspace procedures.
Do not create another lineage or semantic service. Keep each file below 400 lines.

## Configuration tab

Group fields by service and environment. Show field names, descriptions,
required state, and masked secret values. Clicking the dots reveals one
selected value; a replacement stays a draft until Apply. Show whether a draft
differs from the saved value. Do not use placeholders as replacement values.

Apply validates the draft, atomically writes the affected values, recreates
the affected MCP process with its new environment, and checks the endpoint.
A client reconnect is not a server restart. Report each step separately.
If restart or connection fails, keep the new saved values and show the
failure in Integration. This differs from a failed plugin release Apply.

Use one machine-local `.env`; import existing values after resolving its path.
Never overwrite an existing value silently during import. Preserve unrelated
keys and comments. Reject ambiguous duplicate keys instead of guessing.
Plugin copies contain configuration names and references, never secret values.

**Proposed safeguards:** restrict file permissions to the current user; use
atomic replacement; do not return the whole `.env` through a list endpoint;
reveal only the selected field on request. Keep values out of logs, Git diffs,
browser storage, decision documents, release archives, and error messages.
Check request origin for mutating/reveal operations on the loopback API.

## Integration tab and background checks

Show service, exact resource, environment, region, result, check scope,
last-refreshed time, and a concise failure or next action. Details show the
definition source and what operation was checked. Identity access does not
imply dataset access; browser access does not imply API access.

The CLI exposes status and last-refreshed time as explicit fields. UI and CLI
read the same persisted results. Label saved mock data and stale results.
Do not show a configured endpoint as connected without an authenticated read.

The background process performs bounded read-only checks. It does not deploy,
trigger jobs, clear tasks, change omission policy, or send messages. A failed
check replaces the current result; do not keep displaying an old success as
current. Preserve the prior result as history with its original scope.

Resolve resource identity before authentication. Select explicit subscription,
workspace, cluster context, account, and region instead of using global defaults.
Reuse valid sessions and refresh credentials through supported adapters.
If interactive login or MFA is needed, show that state and let the user finish.
Do not pipe `yes` into authentication prompts or treat denied access as a timeout.

For AKS credential setup, set child `KUBECONFIG` and explicit file/context
arguments, select Azure CLI authentication, verify the API endpoint, then read.
See [connection guidance](connections.md). Do not change the normal kubeconfig.

Storage has Alpha, staging, and production, with separate US/Canada production
targets. Resolve Contx datastore kind and client/shared group; do not construct
account names from environment labels. Retain source evidence with the result.

**Proposed defaults:** checks every 5 minutes, a 30-second deadline per probe,
at most 4 concurrent outbound checks, and stale status after 10 minutes.
These values are configurable and unapproved. Background checks never replace
the fresh connection preflight required for a factory ticket. Do not start
duplicate workers for the same application instance or overlapping target checks.

## Harness tab: tools, then skills

Tools show their name, purpose, when-to-call description, input/output schema,
allowed environments, real/mock implementations, configuration references,
and validation results. Open the source in an editor and show a diff before Apply.

Each tool has one typed interface and matching real/mock contracts. A tool
descriptor states required inputs, bounded operation, prerequisites, side
effects, and useful selection guidance. Authentication is an adapter concern;
an agent must not improvise an endpoint or substitute a shell command.

Skills show editable instructions, documentation references, and an explicit
list of allowed tool names. The agent chooses among that list using tool
descriptions. Unknown names and undeclared calls fail at the execution boundary.
Keep fixed deterministic compositions in workflows; model decisions belong in skills.

Sandbox forces every call to a mock, even if a tool also supports real mode.
Never load real credentials or fall back to a real implementation in sandbox.
Mock results remain labeled and cannot satisfy criteria requiring real evidence.

**Proposed sandbox enforcement:** execute editable tool code and mock contract
tests in a credential-free executor with network egress and provider CLI access
disabled. Registry routing alone cannot prevent arbitrary edited code from
making network calls. The executor must prove isolation before sandbox is
offered as enforced. Observe cloud-only restrictions; block unavailable local
validation rather than silently using a disallowed execution route.

The editable PR-filing agent appears with the skills/agents. Editing its
instructions cannot remove the platform's validation, review, or push gates.

## Plugin releases and distribution

Keep the declarative DE plugin in this repository. One version covers the
configuration schema, CLI/MCP tools, mocks, skills, and agent instructions.
Load from a local folder first. Package references and nonsecret definitions;
resolve secrets from the machine-local store only when executing real work.

**Proposed manifest fields:** name, bundle version, required host contract,
configuration references, tool descriptors, skill allowlists, agent entries,
and required build/mock checks. Reject missing references and incompatible
contracts. Do not interpret unvalidated manifest strings as shell commands.

Tool/skill Apply follows this transaction:

```text
draft -> reviewed diff -> isolated candidate -> CLI/MCP builds
      -> mock contract tests -> versioned release -> distribution
```

On any check failure, retain the draft and prior installed version. Do not
create a release or alter active plugin files. There is no separate Release
action. User distribution policy is automatic; other users may choose manual.

For each target, compare installed content, local changes, and the candidate.
Clean targets receive a complete version. A conflict pauses only that target
and presents the diff with Accept overwrite / Keep local edit. Keep the prior
version and local edits on denial; never install a partial bundle. Continue
to other clean targets. This repository is the sole initial target.

**Proposed persistence:** immutable version directories, an atomic active-version
reference per target, and a durable apply journal. Validate before activation;
after interruption, report the last completed phase and reconcile actual
state. Do not claim success from a queued job, or silently repeat a deployment.

## Factory and ticket state

Factory orchestration is optional. Each component skill is directly usable
without running the factory, under the same tool allowlist, permissions,
evidence requirements, and ticket deployment count. Individual skill execution
must not invent a second set of policy checks.

The application command contract is `/factory complete ticket RA-1234`.
It resolves or resumes the ticket, performs any missing specification and
preflight stages, then continues toward PR filing within the agreed scope.
**Proposed:** `/factory spec ticket RA-1234` stops after specification and
preflight. Reject unresolved placeholders such as `RA-####`. A failed resumed
stage or stale approval must be resolved; completion does not skip gates.
The command parser and Codex dispatch remain to be implemented. See the
[SERR lifecycle](../src/workspaces/data_engineering/skills/sdlc/README.md).

Each ticket has a dedicated Codex chat and
`~/ra/<repository>/.worktrees/<ticket-key>`. Use the
[ticket worktree procedure](../src/workspaces/data_engineering/skills/resources/actions/ticket/references/worktree.md).
Reuse only the exact registered ticket checkout. Do not overwrite dirty work,
delete existing branches, or perform broad cleanup when creating a checkout.

**Proposed state model:**

```text
draft -> grilling-with-docs -> connection-preflight -> ready
      -> coding -> testing -> reviewing -> ready-for-push -> ready-for-PR -> filed
```

Failures can pause the relevant stage with a reason and required action.
Code/test/review may repeat within the agreed scope. Deployment is a bounded
subprocess when required, not a required stage for every ticket.

Grilling reads ticket evidence, repository instructions, code, and relevant
docs before asking factual questions. Ask one question at a time. Maintain a
repository decision spec, glossary, and selective ADRs as decisions are made.
Do not push them until the user declares it.

Agree on scope, measurable success criteria, dependencies, resources, and
execution limits before the factory starts. Both user and agent assess
readiness; the user may override the agent's recommendation. Changes to
success criteria need explicit user agreement and affected validation again.

The final grilling step checks every real service required to code and test.
On failure, pause before coding and fix access. The user may explicitly
continue with mocks, but real integration criteria remain unmet and block PRs.
Track overrides visibly; they do not turn a failed check into a passed result.

Pin the ticket's plugin version. An explicit upgrade reruns all required
validation, including connection preflight. Retain old results as history;
they cannot pass the upgraded ticket. Preserve deployment attempts already used.

### Alpha deployment policy

Ask: **Do you approve deploying to Alpha? Or should I postpone to when code is stable?**

Recorded approval covers each deployment in a subsequently requested bounded
loop for the approved ticket scope. Recheck the latest Deployments/Alpha Usage
thread in Slack `#data-internal` before each deployment. Pause if occupied or
unknown. A prior availability result is not a reservation. No Slack posting
is authorized by deployment permission.

Default limit: 5 deployment cycles per ticket. Each deployment attempt counts,
including failures before validation. Coding and local tests do not count.
**Proposed:** persist the attempt before submission; reconcile uncertain
outcomes after interruption instead of resubmitting blindly. A failed attempt
consumes its cycle. Block a sixth attempt unless the user raises the limit.
An upgrade at four attempts leaves one remaining, not five.

### Review, push, and PR filing

An agent reviews the code before push. **Proposed:** use a separate reviewing
agent and invalidate review when the code changes. Review independence still
needs approval. Keep review findings and their resolution with the ticket.

All required criteria must pass before PR filing. The PR-filing agent selects
ticket-specific evidence and follows repository conventions. It cannot waive
failed criteria. If the branch needs pushing, pause in ready-for-push until
the user instructs the push; passing tests does not grant that permission.
After an authorized reviewed push, proceed to filing without another gate
unless another required permission or unresolved condition applies.

## Shared contracts and local state

**Proposed records**, with secrets excluded:

| Record | Required information |
| --- | --- |
| Connection target | Service, environment, region, exact resource, definition source, configuration references |
| Connection result | Target, mode, scope, outcome, last-refreshed time, safe failure category |
| Tool | Name, typed schema, description, prerequisites, effects, implementations |
| Skill | Instructions, allowed tool names, references, plugin version |
| Plugin release | Complete bundle version, contract version, passed checks, packaged content |
| Installation | Target path, installed version, modification state, conflict decision |
| Factory ticket | Scope, worktree, chat reference, pinned plugin, criteria, permissions, state, deployment count |
| Validation evidence | Criterion, code/plugin version, real/mock mode, outcome, evidence location, time |

UI records use plain-language status. Keep internal correlation details out of
human-facing output. Do not store raw production rows, secrets, or arbitrary
tool logs as routine application state.

**Proposed CLI groups:** `serve`, `config`, `connections`, `tools`, `skills`,
`plugin`, `tickets`, and `worktrees`, with explicit targets and JSON output.
Mutations use structured inputs; they do not accept arbitrary shell strings.
**Proposed HTTP resources:** `/api/config`, `/api/connections`, `/api/drafts`,
`/api/plugin/releases`, `/api/installations`, and `/api/tickets`.
Use one application service behind CLI and HTTP, with MCP as a typed capability
boundary. Application HTTP routes do not become a second MCP server by accident.

**Proposed storage:** atomic local JSON manifests and operation journals,
with one writer, outside distributed plugin files. Use file permissions and
locks. A storage technology change must preserve the transaction guarantees.

## Codex host integration: required feasibility check

Define a typed host port for starting or attaching to a ticket chat, sending
the agreed task and policy, receiving progress/permission requests, and
pausing or resuming execution. The standalone application's actual transport
must be verified before promising those operations in the first release.
Tools available inside this chat are not proof of a callable desktop API.

The host must enforce skill allowlists, sandbox restrictions, version pinning,
and pause states. If the chosen host cannot enforce the policy, block that
execution mode; do not claim prompts alone provide isolation. Keep host-specific
SDKs or CLIs in an adapter. Verify this boundary before building the full factory UI.

## Acceptance checks

| Scenario | Required result |
| --- | --- |
| Configuration draft | No saved value or server change until Apply |
| Secret reveal/replace | Only selected values are revealed; no value enters logs, Git, browser storage, or releases |
| Configuration Apply failure | New saved values retained; restart/check failure visible for the exact endpoint |
| Wrong default environment | Explicit Canada request reads Canada while US is selected; normal kubeconfig unchanged |
| Background check | CLI and UI agree on result, scope, and last-refreshed time; failed/stale status is visible |
| Sandbox | All tool calls use mocks; real credentials, endpoint traffic, and provider CLI calls are absent |
| Skill allowlist | Undeclared and unknown tool calls are rejected |
| Standalone skill | A directly invoked skill works without factory orchestration and follows the same permission, mock/real, and validation rules |
| Factory command | A real ticket key resolves to specification or completion; placeholders fail before side effects; resuming preserves evidence and deployment count |
| Failed plugin Apply | Draft retained; no new release or installation change |
| Successful plugin Apply | Builds and mock tests pass; one new version distributed to this repository |
| Conflict behavior | A conflicted target pauses; denial preserves its whole prior version; clean targets continue in an isolated test fixture |
| Ticket preflight failure | Coding pauses; explicit mock override cannot pass required real criteria |
| Version upgrade | Every required validation becomes pending again; deployment count remains unchanged |
| Deployment limit | Five submitted attempts, including failed attempts, block a sixth without an explicit increase |
| Alpha occupied/unknown | No deployment starts; latest Slack evidence and pause reason are shown |
| PR and push gates | Failed criteria block PR; code push requires agent review and explicit user instruction |
| Two end-to-end flows | Complete one edit/release/install flow and one agreed real ticket through PR filing |

Test irreversible and external boundaries with controlled adapters first.
Use authorized real reads for connection acceptance and ticket-specific real
validation after permission. A mock-only factory demonstration is not acceptance
of the real ticket-through-PR requirement. Do not use production mutation as a smoke test.

## Proposals to review before implementation

1. Machine-local `.env` path; proposed `~/.config/de-harness/.env`, with an
   explicit import map and no silent replacement of existing values.
2. Background interval, timeouts, concurrency, and stale threshold above.
3. Independent reviewer requirement, beyond the agreed pre-push agent review.
4. The concrete acceptance ticket and its measurable outcomes, defined by grilling.
5. Codex host adapter feasibility and sandbox isolation evidence.

**Proposed implementation order:** validate host and sandbox boundaries; build
shared typed services and CLI; implement Configuration and Integration; implement
the plugin editor/release path; then connect ticket state, worktrees, docs,
validation, and the PR-filing agent. Keep each increment reviewable.

The approved workspace cleanup is complete; see the
[cleanup record](workspace-cleanup-plan.md). No GitHub push is part of this draft.

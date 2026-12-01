# SERR harness and routines rollout

## SERR

| Layer | Responsibility |
| --- | --- |
| `configurations.yaml` | Enable targets and refer to credential variables. |
| `connections.go` | Resolve configured targets and construct typed connections in the Go adapter. [Airflow](../adapters/airflow/connections.go) uses this layout. Other connectors retain their current adapters. |
| MCP | Define tool schemas and apply operation, target, and access rules. Preview allowlists describe sample choices. |
| Skills | Choose the necessary lookups, handle each stage, and use approved memory. |
| Reflection | Tally each task's stages, attempts, and corrections. Use conversation evidence, documented decisions, and observable events to identify misunderstandings and propose improvements. |

The [four SERR skills](../src/workspaces/data_engineering/skills/sdlc/README.md)
contain the procedures. The harness handles invocation and agreed iteration.
The [local preview](harness-mockup.md) reads its ordered list from the
[plugin catalog](../plugins/data-engineering/plugin.json).
Live task communication requires an authorized Slack thread and connector.
Reflection uses the [task record](../src/workspaces/data_engineering/skills/sdlc/references/task-record.md)
for local retention. Connect a user-confirmed `bc` source before automating
conversation mapping.

## Codex plugin and operations chat

The repository marketplace lists the [SERR plugin](../plugins/serr/plugin.json).
Its four skill entry points load the canonical procedures from the project
checkout. Install it on the Codex host that runs the project.

```bash
codex plugin marketplace add "$PWD"
codex plugin add serr@qtwo-bench
```

Run these commands from the repository root. In the local **SERR Operations**
chat, a daily 9 AM Eastern heartbeat runs
`go run ./cmd/de-harness --check-only --timezone America/New_York`.
It reports connection results and goal status in that chat. The command reads
the local [startup configuration and goal database](harness-mockup.md#terminal-startup).
The heartbeat requests status only. Goal selection and Slack delivery require
their own user action or authorization.

The `bc` shell function calls `plugins/serr/start-codex` for regular launches.
Pass the Codex binary as its first argument and pass all Codex arguments after
it. This enables the installed SERR plugin for the Codex launch, including
`bc app-server`. Keep the existing workspace sync and `bc update` path.

## Model selection

The trusted `qtwo_bench` project supplies the default model for direction and
two named agents for delegated work. Choose a role according to the decision
or work product the task needs.

| Role | Default model | Reasoning effort | Work |
| --- | --- | --- | --- |
| Direction | `gpt-6.2-astra` | `medium` | Set objectives, design the approach, and resolve trade-offs. |
| Workhorse | `gpt-6.2-sol` | `medium` | Implement, debug, and test the accepted design. |
| Courier | `gpt-6-luna` | `low` | Gather facts in parallel, create notebooks, and execute bounded procedures. |

Set direction in `.codex/config.toml`. Edit `.codex/agents/workhorse.toml` or
`.codex/agents/courier.toml` to change the model and reasoning effort for that
agent. The [role guidance](../src/workspaces/data_engineering/skills/resources/model-roles.md)
applies across the four SERR stages. Use the SERR MCP tool `get_model_config`
to inspect the configured models and reasoning efforts for the checkout.

## Daily career messages

The two existing Codex schedules call `go run ./cmd/serr-career` from this
checkout and display its output. Use `challenge` at 9:00 AM Eastern and
`reflect` at 4:30 PM Eastern. The morning command selects one of the seven
competencies at random and saves the name under
`$CODEX_HOME/career-competency/daily-choices/`. The default Codex home is
`~/.codex`. Both commands use the same Eastern calendar date. A second morning
run reuses the saved name. The reflection reports when the choice is missing
or invalid. The desktop app owns the schedule and message delivery.

### Daily chat and run history

Bare `bc` opens the assigned daily chat in the local `qtwo_bench` project.
The first launch of a new Eastern day creates or reuses a dated project chat.
Use `bc serr daily table` to see the date-to-chat assignments. The private
registry lives under `$CODEX_HOME/serr/daily-chats/`. The daily chat links to
its index under `$CODEX_HOME/career-competency/daily-runs/YYYY-MM-DD.md`.
The index contains links to the day's native career runs in this checkout.

Use `bc serr run-now` to request the two existing jobs now. Codex runs each in
a separate project chat and records each in native scheduler history. SERR
checks the completed challenge and reflection against the same competency.
The installed desktop app must be running. This integration depends on the
local desktop scheduler database schema. SERR wakes existing schedules through
their due-time fields. Codex creates the actual history rows and writes the
final replies. The scheduled times remain 9 AM and 4:30 PM Eastern.

## Routines after SERR

Add a Routines view to the current harness after the SERR workflow is ready.
Show the queued events in due-time order with their state, last outcome, and
next occurrence. Use the user's time zone and a stable order for events with
the same due time. Persist queue progress and prevent duplicate Slack delivery
when a scheduler restarts or reprocesses an event.

| Due | Routine | Outcome |
| --- | --- | --- |
| 9:00 AM | Career challenge | Show one competency challenge in the Codex schedule inbox. |
| 9:00 AM Eastern | PL production support | Luna checks the current Jira sprint assignment, records daily DAG processor observations, and queues the full support report after any eligible recovery. |
| Start of day | Initiatives | Send current initiatives, linked tickets, and next steps in Slack. |
| Every 30 minutes | Initiative update scan | Use Luna to gather new, in-scope updates from Slack, Teams, Outlook, and GitHub. A medium-capability model suggests an action in Slack when evidence warrants one. |
| 4:30 PM | Career reflection | Ask about the morning's competency in the Codex schedule inbox. |

For a scheduled initiative scan, confirm the measurable objective, expected
behavior, component scope and dependencies, and required connector access
before enabling recurrence. Pin the source accounts and channels, the
initiative list and ticket source, the working days and scan hours, the
model selections, and the Slack destination. Save separate read cursors for
each source. Verify the scheduled order, a restart, a duplicate update, and
a connector failure before enabling delivery. Suggestions require a user
decision before they cause external changes.

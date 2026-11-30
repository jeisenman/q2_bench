# Personal proactive agent decision spec

Status: design interview in progress. No implementation loop is authorized.

## Objective

Reduce stalled or lost tickets and initiatives through persistent follow-up,
daily ranking, and explicit next actions across the software lifecycle.
The numeric improvement target and evaluation period remain open.

## User decisions

- Integrate with the DE harness. Start with the laptop and use a work queue.
- Run separate Goal Setter, SWE, and Data Insights triage agents on the queue.
- Defer scheduled work while a Slack conversation agent is running.
- Check every 15 minutes; SWE follow-ups are due every 30 minutes.
- Goal Setter runs at 9:00 a.m. and 4:30 p.m., weekdays in Eastern Time.
- No update is necessary when there is nothing to report.
- Propose a ranked daily plan that the user can change.
- Strategic initiatives are in a SQLite database; its location is unresolved.
- Find the competency workbook in email; its identity is unresolved.
- Discover tickets in Jira and repositories through remotes under ~/ra/.
- Communicate only with the user through Slack DMs. Receive messages through
  a WebSocket connection.
- SWE identifies specification and fix work, checks Azure DevOps, and checks
  data-internal for deployment availability.
- Terra may edit and test PR fixes locally without a fresh request. Send the
  diff in Slack and wait for explicit user approval before pushing.
- Flag work as stalled after two working days without progress. Also track
  unanswered reviews and unresolved blockers as stall signals.
- Combine deferred checks into one fresh assessment after conversation ends.
- Prefer API calls; use Luna for discovery and Terra for SWE decisions.
- The user sets no model spending limit.
- When permission is unclear, propose the action and remember prior grants.
- Desired resource access is read access across relevant systems; exact scope
  and existing access must be verified.
- Unattended triage may submit compliant notebooks. Notebooks must use
  readable code and integration-test helpers and follow human-written
  examples, including overrides. Execution and write permissions remain open.

## Unresolved contracts

- Numeric success target and evaluation period.
- Initial release scope and concrete agent acceptance scenarios.
- Queue ownership, concurrency, interruption, and starvation prevention.
- SQLite location/schema and whether it also owns queue and permission state.
- Exact email, Jira, Slack, Azure DevOps, and Databricks resources.
- Permission scope, expiry, revocation, and invalidation after a diff changes.
- Notebook examples, permitted targets, execution rights, and write boundaries.
- Restart recovery, missed schedules, and behavior outside working hours.
- Host integration and compatibility with existing factory execution gates.

## Proposed regression checks

Not yet accepted: durable queue recovery; no duplicate messages or mutations;
correct local schedules; enforced approval boundaries; scheduler deferral
during active conversation; no loss of deferred work; bounded failure handling.

## Publication

Maintain this local spec during the interview. Do not push without instruction,
consistent with the existing harness decision spec.

## References

- [Harness decisions](harness-decision-spec.md)
- [Harness application proposal](harness-application-spec.md)
- [Shared glossary](../GLOSSARY.md)

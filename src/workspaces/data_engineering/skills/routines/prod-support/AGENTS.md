# Daily production support routine

This skill owns the daily production support sequence and its local source
contracts. Codex owns the agent turns and the native 9 AM Eastern trigger.
The routine metrics CLI owns local observation retention. The native schedule
inbox holds the complete final-reply draft. Production
mutations stay behind the existing guarded production-support connectors or an
explicitly authorized, verified Chrome fallback.

Dependencies: Jira, the canonical production-support resource skill, Azure
regional credential actions, Airflow, OMS, Resource Discovery, native courier
and workhorse roles, and the routine metrics/queue commands.

Discovery uses `.codex/skills/daily-prod-support-routine` and the SERR plugin
wrapper. Keep both entries aligned with `SKILL.md`. Do not copy the procedure
into the scheduler prompt.

Validate tool contracts and source DAG names after a connector or di-pipelines
change. Never execute production recovery while testing this documentation.
Run the repository quality command and report unavailable integrations plainly.

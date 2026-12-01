# Spec lookups

Use a lookup when its answer can affect the spec or test. Record the question,
reason, target, access, result, evidence source, and what remains unknown. Check
the current MCP tool schema and target authorization before use.

| Question | Lookup | Why |
| --- | --- | --- |
| What did the user or ticket request? | [Ticket skill](../ticket/SKILL.md) and connected Jira reads | Confirm scope and requirements. |
| What similar changes passed review? | Repository history, connected GitHub PRs and review discussions, and [review history](../../../../jordan/review-history.md) | Check recurring comments, decisions, testing patterns, and deployment evidence. |
| How did a similar change deploy? | Approved scoped memory or local [SERR task records](task-record.md), the prior PR, and its deployment evidence | Reuse verified coordination, ordering, and rollback decisions for matching conditions. |
| Which jobs and fields can change? | [Source-pinned lineage guide](../../../../../../../docs/lineage.md) | Find the affected consumers and replay scope. |
| Is there a smaller change that preserves downstream behavior? | [Formal lineage](../../../../../../../formal-lineage/README.md) | Compare supported paths and constraints. Record unknown coverage. |
| Which client, environment, or resource owns the data? | [Resource Discovery](../resource-discovery/SKILL.md) | Resolve the exact target before selecting a tool. |
| Does test data qualify, or does actual behavior resolve a design choice? | [Discovery skill](../discovery/SKILL.md) and [Data Platforms](../data-platforms/SKILL.md) | Prepare a bounded query or reviewable notebook. Submit only on the authorized target with approved parameters and operation. |
| Which deployments, permissions, and checks are required? | [Alpha validation](../test/procedure.md) and [connection guide](../../../../../../../docs/connections.md) | Check target access, coordination, dependencies, and what evidence will establish success. |

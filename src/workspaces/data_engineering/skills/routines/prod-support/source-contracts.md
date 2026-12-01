# Verified source and connector contracts

Recheck these contracts before live use. Source inspection does not prove that
the same revision is deployed in production.

## di-pipelines

Inspected checkout: `../di-pipelines` relative to the qtwo_bench root.
Source commit: `cd381197def510da480b35c00e738f3e3b767cd9`.
File: `dags/precisionlender/dags/l3_main_graph.py`.

- Client DAGs use `l3-main-<complete-client-uuid>`.
- The regional parent DAG is `l3-trigger-dag`, scheduled daily at 05:00 UTC.
- Parent trigger tasks use `trigger_<client-DAG-ID>` and the parent interval.
- `retry_all_main_graph_tasks` is a PythonOperator task in that parent DAG.
  It runs after all parent trigger tasks with `all_done` and has one configured
  Airflow retry. That configured retry is distinct from this routine's single
  manual action budget.
- The callable reads each expected child DAG from `retry_meta`. For the same
  interval, it can set an untriggered parent trigger to `up_for_retry`, set a
  non-successful trigger to success when a matching child run exists, and
  clear failed child-DAG tasks. This is broader than one validator retry.

High-quality task groups are wired in the same DAG file. Producer mapping and
count semantics come from the canonical production-support investigation
reference. Never assume a deployed graph matches this local source.

## Regional access

`mcpapi/cluster_health.go` maps US-01 to `l3-us01` and CA-02 to `l3-ca02`.
The US helper under the production-support resource skill and the retained
`us_ca_connections_2026_11_24` investigation provide regional AKS examples.
Use the [k8s skill](../../resources/actions/k8s/SKILL.md) to resolve the login
and access commands. Keep credentials out of reports and validate the
subscription against approved regional configuration.

## Available connector boundaries

Resolve current tool schemas at run time. Confirm `PROD_SUPPORT_SOURCE=production`
from fresh process evidence before any production mutation. An MCP session
check alone does not verify a provider read.

- Jira: `searchjiraissuesusingjql` or `jira_search_issues`, plus an exact issue
  read if the query does not return assignment and sprint evidence.
- Production support/Airflow: `inspect_cluster_health`,
  `list_failed_task_instances`, `get_dag_status`, `get_task_log`,
  `get_task_metadata`, `get_task_instance_state`, `has_task_success`, and
  `get_prod_support_omissions`.
- OMS: prefer `remote-data.query_job_evidence` for one Spark attempt. The
  standalone `oms.query_oms` and `remote-data.query_oms` provide bounded KQL.
  Do not run the same query on both servers.
- Exact failed-task mutation: `execute_prod_support_follow_up` validates a
  dry-run and sets `only_failed=true`; it cannot repair a successful producer.
- Changed output: `plan_prod_support_dependency_rerun` and
  `execute_prod_support_dependency_rerun` can include non-failed tasks, but
  require explicit exact runs, terminal runs, an unchanged plan, and approval.
- Neither mutation contract proves the internal all-client effect of executing
  `retry_all_main_graph_tasks`. Missing deployed child-trigger inventory,
  attempt history, full-effect planning, or an authorized browser fallback is
  a broad-retry blocker. Report it; do not infer support from a tool name.

No production connector call was used to validate this skill's source names.

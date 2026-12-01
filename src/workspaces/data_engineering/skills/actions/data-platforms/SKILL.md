---
name: data-platforms
description: Use when a task needs to run Snowflake Cortex, launch a Databricks notebook, inspect ADLS files, query Snowflake, or read production OMS evidence.
---

# Data platforms

Select the operation and approved target from the request. Use each tool's
current schema. Keep credentials out of notebook source and user-facing output.
Return bounded data evidence with its source and scope. Production support
owns OMS classification.

## Databricks, ADLS, Snowflake SQL, and OMS

Use the `remote-data` MCP server for these operations. If the target is unclear,
call `list_remote_data_targets`.

| Target | Tool and checks |
| --- | --- |
| Data Engineering or RA Databricks | Call `make_databricks_notebook`. Review the exact SOURCE for read-only behavior. Pass its digest and an approved existing cluster ID to `run_databricks_notebook`. Submission returns before execution finishes. Retrieve the terminal status and bounded output through the Jobs API. [Databricks guide](references/DATABRICKS.md) |
| ADLS | Call `make_adls_notebook` for an approved dev, staging, US production, or CA production target. Select the environment that maps to the verified storage account. Specify the container, path, format, and read limit. Review generated code before running it in an approved execution environment. |
| Snowflake SQL | Call `make_snowflake_notebook` for bounded read-only SQL. The default is `prod_us`. Use `alpha` or `staging` when the user requests that environment. [Snowflake guide](references/SNOWFLAKE.md) |
| Production OMS | Call `query_oms` or `query_job_evidence` for `pl-oms-us-primary` or `pl-oms-ca-primary`. [OMS and Airflow task translation](references/OMS.md) |

Snowflake SQL notebooks use the optional connector installed with
`uv sync --extra snowflake`. They read runtime environment variables such as
`SNOWFLAKE_PROD_US_ACCOUNT`, `SNOWFLAKE_PROD_US_USER`, and
`SNOWFLAKE_PROD_US_PASSWORD`.

## Snowflake Cortex

Use the Cortex tools on the connected `cortex` or `warehouse` MCP. Specify
`dev`, `stage`, `prod`, or `sandbox` according to the approved scope. These
environment names apply to Cortex. Snowflake SQL notebooks use the names
listed above. Live Cortex results can vary. Sandbox results are recorded
replays.

| Intent | Tool and inputs |
| --- | --- |
| Count tokens | Use `count_cortex_tokens` with the model and text. This operation does not run inference. |
| Run one completion | Use `run_cortex_complete` with the model, prompt, and optional sampling temperature. |
| Run one agent request | Use `run_cortex_agent` with the fully qualified agent name, selected version, and JSON request body. Set `create_thread_if_not_present` only when thread creation is in scope. |

For local Cortex connector setup, use `SNOWFLAKE_<ENVIRONMENT>_*` variables
and the warehouse environment guide in the agentsdk repository. Resolve the
actual configured environment before treating results as live evidence.

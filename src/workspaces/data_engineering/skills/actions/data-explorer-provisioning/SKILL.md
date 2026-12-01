---
name: data-explorer-provisioning
description: Plan, execute, or troubleshoot onboarding a PrecisionLender client to Data Explorer in ThoughtSpot, including organization registration, Snowflake connection provisioning, and content handoff.
---

# Data Explorer provisioning

Resolve the PL client ID, requested environment, Airflow stack, Snowflake
account, and ThoughtSpot cluster and org. Use the exact client ID across the
systems. Confirm which steps are already complete. For a merge request,
diagnosis, or plan, stop at that deliverable. Run or approve each external
change only within the authorized scope. PII is prohibited in Jira and
Confluence. Keep Vault values and connection credentials out of all output.

## Register and verify the org

1. Check the client's entry in `DATA_EXPLORER_CLIENTS` in
   [di-pipelines](https://github.com/precisionlender/di-pipelines/blob/master/dag-utils/temp_data_products.py).
   Add the client once if absent and verify the deployed list in the target
   stack before running the DAG.
2. Inspect the current scope of `thoughtspot_sync_orgs` in that stack. When
   authorized, run it and verify success. It reconciles client orgs, creates
   groups and roles, and assigns internal Q2 Advisory access.
3. Verify the target client's active row in
   `PL_DATA_STUDIO.DATA_EXPLORER.TENANTS`. Match `THOUGHTSPOT_ORG_ID` to the
   actual org in the selected cluster, and verify `ROLE_NAME` against the
   expected Snowflake role. Repair a missing or incorrect mapping through the
   approved procedure before provisioning the connection. A successful
   org-sync run alone is insufficient evidence for the mapping.

## Provision the Snowflake role and connection

1. In [PL Data Studio Infrastructure](https://gitlab.com/q2e/it/terraform/snowflake/q2e/projects/pl-data-studio/infrastructure),
   verify the environment in the current pipeline configuration. Add only the
   requested client to `thoughtspot_beta_clients` in the corresponding
   `vars_{ENV}.tfvars` file. Production uses `vars_production.tfvars`.
   If the client is already listed, inspect the Terraform and connection
   state before proposing another change.
2. Review the merge request diff and Terraform plan for the target
   `PL_<CLIENT_ID>` role, grants, and tenant service credentials. After merge
   and authorization, use the environment's Terraform apply, then the
   dependent connection job. Production uses `apply_tf_prod` followed by
   `update_thoughtspot_sf_connections_prod` on `develop`. Both jobs are
   manual. Check the current [pipeline definition](https://gitlab.com/q2e/it/terraform/snowflake/q2e/projects/pl-data-studio/infrastructure/-/blob/develop/.gitlab-ci.yml).
3. The [connection job](https://gitlab.com/q2e/it/terraform/snowflake/q2e/projects/pl-data-studio/infrastructure/-/blob/develop/utils/update_ts_conns.py)
   reads active tenant rows, skips rows without an org ID, and authenticates
   to each mapped org. It uses the row's Snowflake role and the tenant's Vault
   service credentials. It creates a missing `sf-data-studio` connection or
   updates the existing one. The Terraform list controls resource provisioning,
   while the connection job can also touch other active mapped orgs. Include
   that scope in any authorization to run it.
4. Verify the connection job and confirm `sf-data-studio` exists in the exact
   target org. Verify that the connection can query permitted data with the
   tenant role and that tenant isolation holds. A green pipeline or a visible
   connection alone is insufficient evidence of working access.

## Configure and hand off content

- Run `thoughtspot_setup_version_control` only after connection verification.
  Check the DAG's selected orgs first. Verify the org branch in
  [data-explorer-thoughtspot](https://github.com/precisionlender/data-explorer-thoughtspot)
  and the connection GUID mapping and version-control config in ThoughtSpot.
- Copy the approved templates manually into the target org and verify access
  for the intended groups. Keep content publishing scoped to that org. The
  guide disables broad `thoughtspot_sync_metadata_version_control` for this
  use because it can overwrite client customizations.
- If required datasets or history are missing, verify the current backfill
  workflow, tenant storage pattern, and date range. The guide's
  `qds_4990_backfill_snowflake` is a historical reference. If the chosen
  workflow stages files in ADLS, verify the target staging data, then use
  `snowflake_ingestion` when it applies. Scope the work to the requested
  client and window. Verify the expected data in Snowflake before handoff.

Report which steps were verified, which remain, and the next dependency.
Use the [New Data Explorer Client/Org Provisioning Guide](https://qtwo.atlassian.net/wiki/spaces/DI/pages/16868413/New+Data+Explorer+Client+Org+Provisioning+Guide)
for the source procedure.

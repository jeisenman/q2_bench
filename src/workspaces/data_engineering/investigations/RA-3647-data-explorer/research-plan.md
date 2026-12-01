# RA-3647: Texas Heritage National Bank Data Explorer

Discovery date: November 30, 2026. Source discovery and exact historical
org-sync failure analysis complete; current client provisioning state unresolved.
No provisioning or environment changes performed.

## Problem and objective

Provision Data Explorer in ThoughtSpot for Texas Heritage National Bank,
client `c17c8b87-ac7a-49d2-afc4-d8bba2e86d95`.
The requested outcome is one correctly mapped client org with working client
data access and required content. Runtime completion has not been demonstrated.
Production is the proposed target based on partition metadata; user confirmation
of the target remains pending. No automated investigation/retry loop was started.

The exact Jira search returned one matching ticket: [RA-3647](https://qtwo.atlassian.net/browse/RA-3647).
It names Tony Valdes as the requested user and leaves user creation to Kausik.
An earlier scoped DE search returned 11 related issues; it did not include this
RA-project ticket. A broad initial text search returned 212 matches with more
pages available; unrelated results were excluded from this investigation.

## Question: Is another di-pipelines client-list change required?

- Hypothesis: the client is missing from `DATA_EXPLORER_CLIENTS`.
- Alternatives: the local checkout is stale; source is merged but undeployed;
  runtime org or infrastructure work is incomplete.
- Prediction: the current remote default branch lacks the client UUID.
- Falsification: the remote default branch already contains the UUID.
- Possible resources: di-pipelines Git history, client-list source, Jira.
- Evidence plan: inspect local source, then compare with remote master.
- Code called: `git ls-remote origin refs/heads/master`,
  `git fetch --no-tags origin master`, `git diff <local-pin> origin/master --
  dag-utils/temp_data_products.py dags/data_explorer
  de-jobs/src/datamart/jobs/data_explorer`, and scoped `git grep`/`git log`.
- Notebooks: not needed; Git establishes source membership.
- Baseline: local checkout `5cdec247de0e4e35eb1e727223c6e7f2670cc6a3` lacked it.
- Observations: remote master `659103ba35d0683a57e74d2b9580c75b9cfe97ad`
  contains the entry at line 205. [PR 3043](https://github.com/precisionlender/di-pipelines/pull/3043)
  merged the one-line change on November 24. The inspected DAG and ThoughtSpot
  job files did not differ between the local and remote pins.
- Conclusion: rejected for current remote source. A new list edit would duplicate
  completed work. Deployment and runtime state remain separate questions.
- Solution: verify the deployed DAG version and continue operational provisioning.
- Verification: deployed org-sync inputs must include this UUID in the target
  environment's client metadata and Data Explorer selection.
- Open questions: which version is deployed and when was org sync last run?
- Stop condition: remote source membership established; no code change needed.

## Question: Which remaining provisioning steps are required?

- Hypothesis: org, infrastructure, connection, or content setup remains incomplete.
- Alternatives: provisioning is complete and only user setup or data availability
  remains; the target environment differs from the proposed production scope.
- Prediction: at least one required runtime artifact is absent or misconfigured.
- Falsification: all checks below pass for the exact client and environment.
- Possible resources: Confluence runbook, Snowflake, Airflow, ThoughtSpot,
  GitLab Terraform infrastructure, GitHub content repository, client metadata.
- Evidence plan: establish source dependencies first; then perform bounded
  authenticated reads after the environment is settled.
- Code called: Jira `search_issues`, Resource Discovery `lookup_resources` with
  `identifier_kind=client_id`, Confluence `get_page` for page 16868413,
  and scoped repository reads. No runtime DAG or data query was executed.
- Notebooks: no notebook needed for this source pass. A later reviewed read-only
  Snowflake notebook can inspect the client and tenant rows and bounded data
  availability. Load `data-platforms` and its Snowflake guide before generating it;
  specify the environment explicitly and execute only on approved compute.
- Baseline: [BankUnited PR 2968](https://github.com/precisionlender/di-pipelines/pull/2968)
  also added one client-list entry. This is a source-change example, not proof of
  completed operational provisioning.
- Observations: the provisioning guide requires both di-pipelines and GitLab
  infrastructure work. It warns that broad metadata publishing can replace
  client customizations. Current publisher source still selects active tenants
  and loops across them. Live paused state was not checked.
- Conclusion: unresolved at runtime. Source confirms the dependency chain below.
- Solution: execute only missing steps after verifying existing state and scope.
- Verification: use the proposed before/after acceptance checks below.
- Open questions: environment, deployed version, data availability, tenant/org
  state, GitLab variables and pipeline state, connection, content, and user setup.
- Stop condition: this pass ends with a source-backed sequence and explicit gaps;
  provisioning requires the agreed spec and environment-specific permissions.

## Evidence and architecture

1. Resource Discovery returned one exact client-ID/name match. The response
   identifies a local client index sourced from the Resource Discovery API;
   it does not prove live datastore access or provisioning status.
2. di-scheduling production partition source at
   `137e92ac4411ce40c49794943ad644e43c3539f8`,
   `Deployment/ContxMetadata/production/application_partitions.json:3314`,
   marks the client active, US, shared group `pl-us-dipipeline-prod-01b`, with no
   dedicated client group. This is local metadata, not a live resource inventory.
3. [Client selection](https://github.com/precisionlender/di-pipelines/blob/659103ba35d0683a57e74d2b9580c75b9cfe97ad/dag-utils/temp_data_products.py#L191)
   intersects environment client metadata in
   [org-sync DAG](https://github.com/precisionlender/di-pipelines/blob/659103ba35d0683a57e74d2b9580c75b9cfe97ad/dags/data_explorer/dags/sync_thoughtspot_orgs.py).
4. `SyncThoughtspotOrgsAndGroups` joins `PRIMARY.CLIENTS` to
   `DATA_EXPLORER.TENANTS`, creates org/roles/groups, assigns internal advisory
   users, and writes the tenant mapping. It reconciles all selected clients.
   Source review also found `_update_tenants_in_snowflake` iterates the insert
   collection rather than the update collection. For an existing tenant with
   no org mapping, review this path before running it; no fix was made here.
5. Secure Data Explorer views join tenant IDs to `INSTANCE_PARTITION` and filter
   using `CURRENT_ROLE()`. Test tenant isolation with the client role rather
   than the internal ThoughtSpot role, which has broader visibility.
6. Version-control setup requires `sf-data-studio`, creates a per-org branch in
   [data-explorer-thoughtspot](https://github.com/precisionlender/data-explorer-thoughtspot),
   and configures connection GUID mapping. It reads all active mapped tenants,
   so review existing tenant state and execution scope before invoking it.

## Candidate sequence and calls: execute later, only if missing

| Order | Action and owner | Why / prerequisite |
| --- | --- | --- |
| 1 | Verify deployed di-pipelines contains PR 3043; inspect environment client metadata | Source membership alone cannot make the deployed org-sync job select the client. |
| 2 | Read Snowflake `PRIMARY.CLIENTS` and `PL_DATA_STUDIO.DATA_EXPLORER.TENANTS` for this UUID | Confirm client row, active state, role mapping, and whether an org already exists. |
| 3 | Inspect ThoughtSpot for the existing client org; if missing, plan `thoughtspot_sync_orgs` | Avoid duplicate org creation; this job also reconciles other selected clients. |
| 4 | Infrastructure owner reviews GitLab `pl-data-studio/infrastructure`, correct environment's `thoughtspot_beta_clients`, plan and pipeline | Per runbook, creates `PL_C17C8B87-AC7A-49D2-AFC4-D8BBA2E86D95` role and the org's `sf-data-studio` connection. GitLab state was not inspected. |
| 5 | Plan `thoughtspot_setup_version_control` after connection validation | Requires the connection before GUID mapping and GitHub configuration. |
| 6 | Coordinate a template copy scoped to the new org | Runbook warns against broad `thoughtspot_sync_metadata_version_control`; do not trigger it for this request. |
| 7 | Inspect required client datasets; use `data-platforms` for bounded reads | RA-3647 requires Snowflake data; create a separate ingestion ticket if absent. |
| 8 | Kausik provisions the requested user and verifies role/content access | Explicit ownership in RA-3647; org creation alone is not user provisioning. |

The runbook's `qds_4990_backfill.py` is absent from current master. Current
`snowflake_ingestion_backfill_multi_tenant.py` targets a specific failed-task
list and historical years, not arbitrary new-client onboarding. Do not run it
as a replacement. Inspect the required datasets and design a client-scoped
backfill only if the Snowflake data check proves one is needed.

## Proposed before/after acceptance checks

Before mutation, record existing org, tenant row, connection, deployment state,
client data availability, and content presence. Resolve pre-existing partial
state before choosing the execution path.

After provisioning, require exactly one active tenant mapping to the intended
org and client role; one expected Snowflake connection in that org; working
version-control mapping if required by the current owner; required content
visible to the intended user; and required datasets queryable with the client
role. Verify that no other client's rows are visible and that other orgs'
custom content was not overwritten. Confirm user setup with Kausik.

No local di-pipelines test suite, notebook, DAG, deployment, Terraform operation,
user creation, or live Snowflake/ThoughtSpot validation was run in this pass.

## Sources

- [Provisioning guide, version 10](https://qtwo.atlassian.net/wiki/spaces/DI/pages/16868413/New+Data+Explorer+Client+Org+Provisioning+Guide)
- [RA-3647](https://qtwo.atlassian.net/browse/RA-3647)
- [Existing merged implementation](https://github.com/precisionlender/di-pipelines/pull/3043)
- [Infrastructure repository referenced by the guide](https://gitlab.com/q2e/it/terraform/snowflake/q2e/projects/pl-data-studio/infrastructure)
- [ThoughtSpot org isolation: public reference](https://developers.thoughtspot.com/docs/orgs)

The vendor reference explains org isolation; it does not establish this client's
provisioning state. No lineage service was queried and no formal-lineage or
runtime equivalence claim is made.

## Follow-up: Why does org sync keep failing?

Investigation scope: US-01 production `thoughtspot_sync_orgs`, November 1 through
the November 30 check. This is a focused incident investigation, not a regional
health audit. Production is confirmed by the failed job's `de-prod-us-01` input.

- Question: is Texas Heritage's configuration causing the repeated failures?
- Hypothesis: the client cannot be created because the shared org-sync job
  encounters a conflicting org for another client and stops.
- Alternatives: a Texas Heritage API error, Snowflake authentication failure,
  missing data, or a different/newer failing job than the attempts located here.
- Prediction: the exact log ends at another client's org-creation request.
- Falsification: the failing request targets Texas Heritage or another stage.
- Possible resources: Airflow task history and exact logs, deployed job inputs,
  Snowflake tenant mapping, ThoughtSpot org inventory, pinned source code.
- Notebooks: none executed. A bounded read-only mapping query is the next
  discriminating data check, through an approved connected Snowflake workflow.
- Baseline: existing clients complete role/group reconciliation before the
  conflicting client reaches `orgs_create` in the same attempts.
- Conclusion: shared-job HTTP conflicts confirmed. A stale mapping is a likely
  explanation, not yet proven by a direct ThoughtSpot/Snowflake comparison.
- Solution: first reconcile exact existing org identities with tenant mappings;
  do not delete orgs or retry blindly. Plan code corrections separately.
- Open question: does the user mean these attempts or a newer job/environment?
- Stop condition: terminal failures explained; cross-system confirmation blocked
  by absent browser access and no direct ThoughtSpot read connector.

### Reproducible audit trail

The Airflow connector returned no ThoughtSpot failures after November 24.
The expanded November inventory located the following org-sync failures:

| UTC attempt start | Client being processed | Observed terminal evidence |
| --- | --- | --- |
| November 18, 17:08 | Wilmington Savings Fund Society / WSFS | Mapping value was absent; `orgs_create` returned HTTP 409 Conflict. |
| November 20, 18:01 | BankUnited N.A. | Mapping value was absent; `orgs_create` returned HTTP 409 Conflict. |

Both attempts remain failed in exact task-state reads. Texas Heritage's UUID
is absent from the logged `dataExplorerClients` input in both attempts. They
predate the November 24 client-list merge. They cannot establish a failure of
Texas Heritage's own creation request or prove the latest deployment includes it.

To reproduce the read-only evidence collection:

1. Call `list_failed_task_instances(region="US-01", since="2026-11-24T00:00:00Z")`.
2. Since no relevant failure is returned, call it for
   `since="2026-11-01T00:00:00Z"`; filter by exact DAG `thoughtspot_sync_orgs`.
3. Call `get_dag_status` for that DAG. It exists and was unpaused at inspection.
4. Pass each unchanged returned failure to `get_task_log`. Read the complete
   log, including selected clients, the last provisioned client, and traceback.
5. Read each exact task state with `get_task_instance_state`.
6. Use `has_task_success` for the same DAG/task from November 20 at 18:02 UTC
   to November 30 at 19:01:50 UTC. It returned no matching success. This does
   not rule out a currently running task, another environment, or later work.
7. Compare the stack with `sync_orgs_and_groups.py:360-368`, `:402-407`, and
   `:309-320` at the source pin recorded above. The deployed traceback names
   the same org-creation code path; the full deployed archive commit is unknown.

Minimal exact task identities are retained only in the ignored internal
evidence ledger. Full raw logs were not added to the repository. No OMS fallback
was needed because exact Airflow logs were available. No retry was submitted.
Chrome verification was attempted by the browser agent but unavailable because
the browser access host was unavailable. No claim of UI/connector parity is made.

### Why this pattern can repeat

The code uses the Snowflake mapping to decide whether to create an org; it does
not first resolve an existing ThoughtSpot org by exact name. An unmapped existing
org could therefore cause a create conflict on every retry. HTTP 409 alone does
not establish the precise server conflict, and its detailed response body is
not present in the inspected traceback.

Two source defects amplify incomplete provisioning:

- Tenant mappings are persisted only after the entire client loop. If a later
  client fails, previously created ThoughtSpot orgs can remain without persisted
  mappings. This is a source-derived failure mechanism, not proof of how these
  two particular orgs lost their mappings.
- `_update_tenants_in_snowflake` iterates `data_explorer_tenants_to_insert`
  instead of `data_explorer_tenants_to_update`. Existing tenant rows that need
  an org mapping are therefore not updated through their intended collection.
  The inspected attempts fail before that method, so this defect is not their
  direct exception.

### Next checks and proposed correction boundaries

Read the exact production ThoughtSpot org names for WSFS, BankUnited, and Texas
Heritage, then compare their identities with `DATA_EXPLORER.TENANTS`. A targeted
read-only SQL projection should select only `CLIENT_ID`, `ROLE_NAME`,
`IS_ACTIVE`, and `THOUGHTSPOT_ORG_ID` for the three exact client UUIDs. Confirm
the matching `PRIMARY.CLIENTS` rows and the currently deployed org-sync input.
Do not change mappings until each target org identity and environment is proven.

If a code change is approved, specify exact-name reconciliation with ambiguity
checks, correct the update collection, and preserve confirmed mappings across
partial failures. A generic catch-and-ignore for HTTP 409 would hide conflicts.
Before/after validation should cover a new client, an existing mapped client,
an existing unmapped org, an ambiguous/conflicting org, and interruption after
one client succeeds. Required outcome: repeat execution creates no duplicate
org and retains correct client-to-org mappings. Keep other client customizations
and the content-publishing DAG outside the fix scope.

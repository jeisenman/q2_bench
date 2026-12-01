# Data selection and Databricks validation

## Find test data

Use this workflow to find Alpha source data for downstream tests of the
changed job or fields:

1. Inspect changed fields and `job_reference` declarations in pinned Git
   source. Shortlist the declared datasets, versions, formats, paths, and relevant
   Contx storage metadata before you make a remote call.
2. Trace each changed DAG task through its `job_reference` to the job's primary
   input dataset, version, format, and required new fields. Do not substitute a
   downstream copy or data from another system for the primary dataset.
3. Use `lookup_contx_resources` to confirm the Alpha Contx shortlist
   for the client. Select only storage or DataLake resources that can contain
   those primary datasets.
4. Use `lookup_azure_resources` for the relevant Alpha resource group. If it
   returns `login_required` or `subscription_access_required`, run the exact
   returned `az login` command, or ask the user to complete it, before retrying.
5. Search the shortlisted accounts for the dataset names and paths declared by
   the changed jobs. Prefer client
   `99b9412b-70fd-4221-8431-d1b3934889ec` because its test data is consistent
   across environments.
6. Use the remote-data MCP to generate a bounded read-only notebook, or run the
   repository's approved read-only discovery script. Download only the
   smallest relevant file or partition into an ignored temporary directory.
7. Inspect its schema and bounded counts. A candidate qualifies only when the
   primary dataset contains every new field and each new field has at least one
   non-null value. An absent or all-null field fails the data standard.
8. Record the client, environment, datastore, primary dataset, partition,
   field names, row count, and non-null counts. Delete temporary downloads
   after recording the evidence.

If no Alpha candidate qualifies, record the negative Alpha evidence. Repeat the
bounded candidate search using staging Contx, Azure, and schema evidence.
Report the staging results separately as proposed test data.

## Finding Production Data

If staging also lacks qualifying non-null data, read
[Databricks field-flow validation](databricks-field-flow.md). Use
production Contx stores only for bounded, read-only discovery of clients whose
primary upstream dataset contains the field with non-null values.

Use the remote-data MCP to generate and run the reviewed
[DE notebook template](../scripts/de_notebook.py):

- use Data Engineering Databricks for production source discovery;
- use RA Databricks only when tracing an RA source or transformation requires
  the RA workspace;
- follow the changed DAG task through `job_reference` and dataset declarations
  before choosing either target.

After you find a representative production candidate, call
`upload_databricks_integration_branch` for `master` and the selected
`RA-####` branch. Run identical bounded inputs through both versions and
compare row/key counts, schemas, dropped or duplicate rows, and per-field
non-null counts.

If natural integration data cannot exercise the field, monkey patch only the
notebook-local input DataFrame using bounded production-derived values. Assert
that row and distinct-key counts are unchanged. Never persist the patched
input. Report the result as synthetic flow evidence, not natural Alpha or
staging evidence.

## Deployment handoff

Give the `deploy` skill the exact repository, branch or commit, target
environment, changed paths, and expected post-deployment check. It owns
`deployment.md`, deployment scope, Azure execution, approvals, stage polling,
retries, and deployment completion evidence.

After deployment succeeds, use the completion timestamp to select a new
Airflow run and continue testing here. Databricks branch uploads used only for
bounded notebook comparisons remain test setup rather than an environment
deployment.

## Loop Testing

Loop testing supports two targets:

- Alpha for deployed DAG and job validation;
- Databricks for bounded branch comparison or notebook-local synthetic input
  testing.

Before either repeated loop, confirm with the user the numeric objective and
measurement, behavior change, components/dependencies, and required connections.
Record authorized actions, iteration limits, and stop conditions. Start by
finding qualifying test data and recording why it exercises the changed behavior.

### Alpha loop

Use [the Alpha test procedure](../procedure.md) to coordinate the loop.
It owns the confirmed objective, data plan, iteration state, Slack coordination,
isolated kubectl execution plan, and stop conditions. This action supplies
qualifying data and result checks; `deploy` owns all deployment operations.

Qualify inputs before development and deployment. Link the auditable lineage,
Contx, Azure, and live Alpha schedule evidence. For inadequate data, use the
[test-data plan](test-data-plan.md) and bring
generation or file-replacement decisions into grilling. Do not mutate inputs
as part of read-only discovery.

For each deployed commit, verify successful required stages, choose a new Alpha
run after deployment, and validate the smallest producer and agreed consumers.
Record source population, schema, row/key counts, and relevant field values.
Collect exact input, task, artifact, and bounded failure evidence before handing
a defect back to implementation. Do not silently commit, push, broaden a rerun,
or reuse earlier-commit evidence as proof for the current change.

### Databricks loop

For every commit that is ready to compare:

1. Upload the exact branch commit through the approved remote-data workflow.
2. Run identical bounded inputs through the baseline and branch archives.
3. Poll the submitted runs to terminal states.
4. Compare row and key counts, schemas, dropped or duplicate rows, and relevant
   non-null counts.
5. On failure, collect the exact archive commits, notebook runs, logs, and input
   evidence before changing code.
6. Apply the smallest supported fix and run checks in the permitted environment.
7. Commit and push only within existing authority, upload the new commit, and
   repeat the comparison within the agreed limits.

Do not invoke `deploy` for a notebook-only Databricks comparison unless the
test also requires an environment deployment.

Record the commit, environment, input partition, and run ID for each
iteration. Do not reuse evidence from an earlier commit as proof for a later one.
Stop when the expected downstream result passes, the user declines another
external mutation, or progress requires a new decision or credential.

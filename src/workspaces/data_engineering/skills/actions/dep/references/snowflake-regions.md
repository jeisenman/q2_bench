# Snowflake regional deployment scope

Use this gate when a `di-pipelines` diff changes Snowflake runtime behavior.
Production deployment must select only regions with an explicit regional
Snowflake target. The current expected result is US only, but verify it for
every deployment instead of hard-coding CA exclusion.

## Detect a Snowflake change

Classify the diff as Snowflake-impacting when any changed production file:

- is under `de-jobs/src/datamart/jobs/snowflake/**`;
- is a `ds-jobs` implementation that reads from or writes to Snowflake;
- is a DAG whose changed task uses the `Snowflake` datastore or resolves to a
  Snowflake job; or
- changes dataset metadata consumed by a selected Snowflake load or evolution.

A filename, test, comment, or documentation mention alone does not select the
Snowflake regional gate. Trace the changed runtime code or `job_reference`.

## Resolve regional capability

Derive candidate production regions and their stack names from the Azure
pipeline YAML and environment variables at the exact deployment commit. Then
inspect the current production Contx datastore inventory using the
`resource-discovery` skill or its configured `di-scheduling` checkout.

For each candidate region:

1. Select records whose exact datastore `kind` is `Snowflake`.
2. Confirm that a record is assigned to the candidate stack or its deployment
   group.
3. Require that the record itself is a target for that sovereignty region.
   Its name, region/location, account or host classification, and non-secret
   target identifier must consistently identify that region.
4. If a changed DAG has an explicit runnable-stack allowlist, require the
   candidate stack to be present.

Group membership grants access; it does not prove that the region has its own
Snowflake target. For example, a CA stack listed on a datastore named for US,
located in a US region, or backed by a US target remains a US Snowflake
resource and does not make CA deployable.

Classify the result:

- `supported`: an explicit region-local Snowflake target exists and any
  changed DAG permits the stack;
- `unsupported`: the complete lookup succeeded but no region-local target
  exists, or the changed DAG explicitly excludes the stack;
- `unknown`: the inventory is unavailable, incomplete, ambiguous, or
  contradicts the DAG or target configuration.

Stop before triggering or approving production when any candidate is
`unknown`. Never broaden deployment to all regions as a fallback.

## Select and record stages

For a Snowflake-impacting change, retain the ordinary build, test, package
publication, Alpha, and staging prerequisites for each changed component.
In production, select only the DAG and job stages for `supported` regions.
Exclude CA stages when CA is `unsupported`, even if the generic pipeline
normally deploys DAGs or jobs to CA.

Record this evidence in the deployment plan:

| Region | Stack/stage | Capability | Evidence source | Reason |
|---|---|---|---|---|
| US |  |  |  |  |
| CA |  |  |  |  |

Do not record users, secret references, credentials, or raw configuration
payloads. If the selected Azure workflow cannot skip an unsupported region,
report a workflow gap and do not trigger or approve the broader deployment.

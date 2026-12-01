# Auditable Alpha test-data plan

Read this during Discovery and Grill with Docs, before implementation or an
Alpha loop. Use existing evidence first, then the smallest bounded remote reads.

## Build the evidence path

1. **Trace lineage.** From the changed field/job, resolve primary input contracts,
   upstream producer jobs, dataset versions, and downstream consumers. Use
   the explanation procedure in `lineage` and source declarations. Record source pins, graph age,
   unresolved edges, and exact `job_reference` values. Confirm stale or incomplete
   graph edges in code. Follow required semantic synchronization if using the
   Researcher snapshot. Do not guess paths from dataset labels.
2. **Resolve clients in Contx.** Inspect the applicable `contx/` checkout and
   `di-scheduling/Deployment/ContxMetadata/alpha` where relevant. Use
   `resource-discovery` to resolve unique clients and effective datastore
   precedence. Record the checkout revision, client, Alpha environment, region,
   account, container/filesystem, and declared path convention. Client existence
   in Contx does not prove a partition exists in Azure.
3. **Check live Alpha Airflow.** Read the current DAG/task definitions, schedule,
   timezone, logical/data interval, pause state, dependencies, recent terminal
   states, and available next-run timing. Record collection time and source link.
   Explain when the upstream producer can supply the needed partition and which
   scheduled writers might overwrite a fixture. A schedule is not proof of
   completion or data arrival. Treat unknown next-run timing as unknown.
4. **Inspect Azure data.** Use the resolved Alpha storage targets and declared
   paths. Follow [test candidate selection](data-validation.md#find-test-data) and
   `data-platforms`'s reviewed
   read workflow. Use the static candidate helper only where local execution is
   allowed. Pin client, version, UTC window, file/row limits, and source revision.
   Retain bounded file listings, schema and aggregate population evidence,
   qualifying values, and key/relationship checks. Keep credentials and raw rows
   out of Git. Missing fields, null values, empty files, and missing partitions
   are separate findings.
5. **Connect input to outcome.** Record the exact files and reader selection,
   producer command/task, required deployment artifacts, expected transformed
   values, and downstream checks. Show that the selected data exercises the
   acceptance criterion, not only that the job can read it.

Retain this chain for every acceptance criterion in the investigation and spec:

| Criterion and input condition | Lineage/source pin | Contx/client/Alpha datastore | Exact Azure file or partition and qualification | Live Alpha schedule/run evidence | Test execution and expected output |
| --- | --- | --- | --- | --- | --- |
| Observable condition and expected result | Producer, upstream jobs, schema/version, revision, gaps | Revision, resolved client and effective resource | Safe path, format, fields, bounded counts and collection time | DAG/task, interval/timezone, observed status, schedule conflicts | Reviewed launcher/manifest or task selection, output isolation, regression proof |

Every observation needs a dated source link or path and exact non-secret read
inputs so another engineer can reproduce it. Mark planned and completed reads
separately. Report `qualified`, `fixture proposed`, or `blocked` per criterion.

## When natural Alpha data is inadequate

Retain the negative evidence and identify the missing field, value, partition,
or producer. Compare these options in grilling:

- Wait for or run the exact upstream Alpha producer within approved scope.
- Use another existing Alpha client/partition that satisfies the same contract.
- Generate an isolated fixture from an approved source or notebook-local frame.
- Propose controlled replacement of one Alpha input file as described below.

Staging or production discovery is read-only under its owning skill. Such data
is a candidate, not Alpha proof or permission to copy it. Confirm authorization
and data-handling constraints before transferring any production-derived file.
Do not persist patched production inputs. Label synthetic coverage separately
and state what natural source population remains unproved.

## Proposed Azure file replacement

This is a plan for the spec, not an instruction to mutate Azure in discovery.
Prefer an isolated test prefix when the job supports one. If the actual Alpha
reader requires its normal input name, document this reversible sequence:

1. Select one exact Alpha file and record its account, container/filesystem,
   full object key, format/version, current object version or ETag, and readers.
2. Download the smallest approved file to an ignored, access-controlled temporary
   location, or use the supported cloud-only workflow. Keep the original intact.
3. Prepare a separate candidate with only the agreed added or modified fields.
   Retain the generation source, schema, type/encoding/compression requirements,
   key invariants, expected value changes, and bounded qualification results.
   Raw customer rows and secrets must not enter tracked files.
4. Confirm the reservation and schedule window, then propose renaming the current
   object to `path/to/currentname-versionog` and uploading the candidate under
   the exact original key. Record the real source, backup, and replacement names
   in the spec. The backup must not match the reader's file glob or directory
   scan; otherwise choose an excluded backup location. Do not overwrite an
   existing backup or rename an entire partition.
5. Verify the storage type supports the planned operation. A portal rename may
   be an atomic ADLS rename or a blob copy/delete sequence. Resolve the supported
   API/portal procedure and permissions; do not assume atomicity. Record current
   versions and prevent replacement if the object changed since inspection.
6. The spec must identify the operator, exact approved mutation, readers/writers
   affected, execution window, and rollback for failures between each step.
   Obtain approval of that concrete file plan before changing remote state.
7. During authorized testing, confirm backup integrity and replacement readability
   before running the job. Keep other readers/writers out of the window. Restore
   the original name/content after the test as agreed, verify restoration, and
   remove only the approved temporary objects. Stop on unexpected file changes;
   never overwrite a newer legitimate upstream file to force restoration.

Use Azure Portal only when the project permits browser work; delegate screen
control under repository instructions. In cloud-only work, use supported APIs,
the native Databricks CLI, and reviewed remote notebooks. No local Python,
containers, Chrome, or Playwright are allowed there.

## Grilling decisions and readiness

The accepted spec includes the evidence-path table, expected and baseline
results, selected data strategy, fixture-generation source if needed, job and
consumer scope, deployment order, Alpha reservation, kubectl context/namespace,
output isolation, mutation authority, rollback/cleanup, iteration budget, and
stop conditions. Ask one consequential question at a time for unresolved choices.
The absence of adequate data blocks execution until an approved strategy can
satisfy the criteria. Do not silently reduce coverage to get a passing result.

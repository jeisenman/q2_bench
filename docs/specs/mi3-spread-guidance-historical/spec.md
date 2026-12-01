# MI3 Spread Guidance historical delivery

Draft for the SERR Spec interview on December 1, 2026.

## Question

Can the existing MI3 flow deliver the 190,571,492-byte searchable CSV to
Andi by raising the request ceiling to 200 MiB, then produce the expected
Spread Guidance matrix in historical storage?

## Problem and evidence

The Spread Guidance Market Matrix requires a validated `CaByBankRegion`
Parquet partition in `l3-historical`. The November 30 US-01 matrix task
exited successfully on empty input and did not produce a file.
[Airflow task](https://airflow-us01.precisionlender.com/dags/l3-main-076939cf-4a4a-4fa4-a5e6-44a4c8d33bb2/grid?dag_run_id=manual__2026-11-30T05%3A00%3A00%2B00%3A00&task_id=spread_guidance_market_matrix.spread_guidance_market_matrix&tab=logs)

| Source | Finding | Limit |
| --- | --- | --- |
| [Incident report](https://precisionlender.slack.com/archives/D0C1434CX4L/p1796150301428699) | The validated August 31, 2026 CSV was 177,457,100 bytes. The DI uploader rejected a 190,571,492-byte reserialization before the HTTP upload. | The original upstream task log was unavailable for independent inspection. |
| [MI3 branch and dependencies](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/dags/precisionlender/dags/market_insights_3_raw_output.py#L585-L592) | Validation and its date check precede the Andi upload group. All seven historical copies wait for that group. Internal, client and Snowflake jobs wait for the historical group. | A full-group change can affect more destinations and datasets than the matrix needs. |
| [Historical copy](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/dags/precisionlender/dags/task_groups/main/mi3_historical_copy_jobs.py#L40-L60) and [matrix writer](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/ds-jobs/src/datascience_jobs/jobs/reports/market_insights/spread_guidance_market_matrix.py#L113-L166) | The copy produces the Parquet input. The separate matrix job writes a CSV under a write-time partition based on the source date. | A successful Airflow task alone does not prove either output exists. |
| [DAG history](https://github.com/precisionlender/di-pipelines/commit/1e0d24aec3) and [matrix dispatch history](https://github.com/precisionlender/di-pipelines/commit/6ba78d7f3) | The client-specific historical group has been behind Andi since 2022. Matrix dispatch to client storage has been disabled since September 2022. | This is Git evidence about the named DAG paths. |
| [Uploader](https://github.com/precisionlender/di-pyjobs/blob/494538ce357f7a8a2362a0b8bc358b0e5b55205a/di_pyjobs/client/andi.py#L339-L354) and [115 MiB Andi change](https://github.com/precisionlender/andi-gallery/commit/2e3a144a3c03f70763b603f8fe302c7510683a6d) | The client-side size guard precedes the upload. Even 115 MiB is smaller than the reported payload. | The code does not establish which limits are deployed today. |

## Steps to re-create

1. **Verified read-only.** Open the November 30 US-01 matrix task linked
   above. Confirm that Airflow shows success after an early exit on empty
   input. Confirm that its log has no matrix write.
2. **Reported incident.** Open the linked MI3 incident report for the
   August 31 validated partition. Confirm the reported 190,571,492-byte
   payload and 104,557,600-byte limit. The original upstream task log
   remains unavailable.
3. **Proposed reproduction in isolation.** Use the baseline DI uploader
   at the pinned source revision above with a noncustomer searchable CSV
   of exactly 190,571,492 serialized bytes. Replace the HTTP session with
   a recording test double. Invoke the normal upload path. Expect
   `OversizedFileException` against that revision’s 120,286,240-byte
   threshold and zero upload requests. This reproduces the rejection class
   at a known source revision. The incident reported a different deployed
   threshold.
4. **Proposed verification in Alpha.** With candidate API and DI images,
   run the same-size searchable fixture through POST and PUT on the test
   ingress. Use the acceptance checks below for available status, stored
   content, and the request boundary.

## Related work

- The original MI3 copy design deliberately made seven client-specific
  historical copies wait for Andi. The replacement PR retained that order
  after staging retesting.
  [Original PR](https://github.com/precisionlender/di-pipelines/pull/1070)
  [Replacement PR](https://github.com/precisionlender/di-pipelines/pull/1088)
- The matrix output uses the source partition date. Its disabled dispatch
  was a separate decision about copy jobs that assumed the execution date.
  [Matrix design](https://github.com/precisionlender/di-pipelines/pull/1205)
- The 2024 Snowflake integration added consumers after the historical copy
  group and retained the Andi prerequisite.
  [Snowflake integration](https://github.com/precisionlender/di-pipelines/pull/2397)

## Accepted scope

Raise the Andi data-upload request limit to **200 MiB (209,715,200 bytes)**.
Keep the DI uploader's existing 300,000-byte reserve for multipart fields
and headers. Its maximum file payload becomes **209,415,200 bytes**.
The reported 190,571,492-byte CSV fits with 18,843,708 bytes of file headroom.

The user requested a separate Andi API PR. The change covers the API limit,
the shared DI uploader limit, and the DI image that carries that uploader.
The CSV representation, filename, authorization, MI3 validation and date
check, DAG order, and output paths stay as they are. The disabled matrix
dispatch stays disabled. The validated input already passed the validator
for this incident. The specification covers the size contract and its
deployment, with historical replay proposed as a separately scoped step.

## System and transfer

```mermaid
flowchart LR
    V["MI3 validator"]
    S["Validated CaByBankRegion CSV<br/>market-insights-historical"]
    D["DI uploader<br/>209,415,200-byte file limit"]
    A["Andi Gallery API<br/>200 MiB multipart request"]
    H["Historical Parquet copy<br/>l3-historical"]
    M["Spread Guidance Market Matrix CSV<br/>l3-historical"]
    V --> S --> D --> A
    S --> H --> M
    A -->|"Existing success prerequisite"| H
```

The client-specific Andi group includes other upload tasks. Its existing
success prerequisite still applies to the seven historical copies. Internal,
client and Snowflake copies remain downstream of that historical group. Scoped
lineage verification should compare the existing MI3 and matrix dependency,
dataset, partition and consumer contracts before and after the change. A
code-level lineage pass does not establish successful transfer or file output.

## Change and PRs

1. **`andi-gallery` API PR.** Set the effective request limit for the external
   data upload POST and PUT handlers to 200 MiB. Both accept multipart
   `IFormFile` and currently share a 115 MiB request limit. Set or verify an
   action-level multipart section limit that admits the DI maximum. ASP.NET
   Core's default multipart section limit is 128 MiB. Verify the effective
   Kestrel and ingress or gateway limits for the actual production URL.
   Prefer settings scoped to these handlers and their route. If the hosting
   configuration requires a broader change, identify affected routes and
   test that unrelated endpoints retain their existing limits.
   [POST and PUT handlers](https://github.com/precisionlender/andi-gallery/blob/bebf6b80be35e5e3cb96cf0b226b2d885a057373/src/Gallery/Features/API/External/Data/DataController.cs#L136-L231)
   [ASP.NET multipart limits](https://learn.microsoft.com/en-us/aspnet/core/mvc/models/file-uploads#multipart-body-length-limit)
2. **`di-pyjobs` uploader PR.** Apply the new contract to both create and
   replace operations. Set the existing maximum part size to 200 MiB minus
   300,000 bytes. Preserve early rejection above the cap and update the
   documented limits. Publish a distinct package version through the existing
   feed pipeline. Confirm the feed version and package contents before
   updating the consumer.
   [Shared uploader](https://github.com/precisionlender/di-pyjobs/blob/494538ce357f7a8a2362a0b8bc358b0e5b55205a/di_pyjobs/client/andi.py#L343-L367)
   [Package pipeline](https://github.com/precisionlender/di-pyjobs/blob/494538ce357f7a8a2362a0b8bc358b0e5b55205a/azure-pipelines.yml)
3. **`di-pipelines` dependency PR.** Pin and lock that package release.
   Build a versioned Celery job image with the package and prove that the
   Airflow worker executing the MI3 batch upload uses its digest and venv. Include any paired image the established
   release requires. A code-only deployment uses the existing installed
   client. The normal job-image tag pipeline releases the dependency change
   through staging and production. Keep DAG definitions and the Data
   Science job package out of the diff unless later evidence requires them.
   [Dependency pin](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/pyproject.toml#L69)
   [Image release procedure](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/CONTRIBUTING.md#L147-L174)

## Acceptance checks

Use a noncustomer CSV fixture with the existing schema and reproducible byte
size, headers and row count. Use `searchable=true` for the incident-size and
boundary POST and PUT cases, as the MI3 job does. Wait for the status to
reach `available` and retrieve the saved file and a known indexed record.
An HTTP 202 or a stored blob can precede an indexing failure. The DI
uploader returns after the upload response, so use a separate read-only
status and retrieval check. The API copies searchable CSVs into memory and
enqueues indexing. DI also materializes a Python list with one reference
per payload byte. On 64-bit workers this list alone uses about 1.4 to 1.6 GiB
for the incident and boundary fixtures, before CSV and HTTP buffers. Verify
peak memory under representative API and DI worker concurrency.
[MI3 upload settings](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/ds-jobs/src/datascience_jobs/jobs/dispatch/andi/market_insights_to_andi/client_specific/ca_by_bank_region_to_andi.py#L14-L17)
[POST processing](https://github.com/precisionlender/andi-gallery/blob/bebf6b80be35e5e3cb96cf0b226b2d885a057373/src/Gallery/Features/API/External/Data/PostData.cs#L121-L159)
[PUT processing](https://github.com/precisionlender/andi-gallery/blob/bebf6b80be35e5e3cb96cf0b226b2d885a057373/src/Gallery/Features/API/External/Data/PutData.cs#L121-L171)
[DI upload memory and return behavior](https://github.com/precisionlender/di-pyjobs/blob/494538ce357f7a8a2362a0b8bc358b0e5b55205a/di_pyjobs/action/upload.py#L347-L363)

Record the test input fingerprint, measured
multipart request size, response, resulting file size and content checksum or
equivalent row and field validation. Run through the actual ingress and
deployed API with the candidate DI image. Check every applicable action in
the tested population. A missing test case is unverified.

| Population or case | Baseline | Target and pass condition |
| --- | --- | --- |
| POST create and PUT update with 190,571,492-byte files | The incident stopped at the DI client. The current API contract also caps the request at 115 MiB. | Both methods accept the expected bytes through the live test route. The expected file reaches `available`, can be retrieved, and matches the input checksum or the expected row and field values. A known indexed record can be queried. |
| DI maximum and maximum plus one byte | The current client rejects payloads above 120,286,240 bytes in source. | A 209,415,200-byte file is sent and accepted when the actual request is at most 209,715,200 bytes. A 209,415,201-byte file is rejected before transport, with no file change. |
| HTTP request over 200 MiB | API source currently limits whole requests to 115 MiB. | Send a multipart request over 209,715,200 bytes using a direct authenticated test client through the deployed ingress. It receives an explicit size rejection, expected HTTP 413, with no new or replaced file. |
| Ordinary files, access and errors | Current small POST and PUT operations and existing authorization are the baseline. | Small valid files still publish. Required file and authorization checks still work. The updated path produces no OOM, eviction or temp-storage exhaustion under the agreed representative load and the MI3 task stays within its existing 10-minute execution timeout. Capture elapsed time, peak memory and temp storage for both the API and the DI worker against current limits. |
| MI3 graph and scoped historical output | Missing dates skip and validation failures block both branches. The cited matrix task succeeded on empty input and produced no file. | Graph comparison preserves the date guard, all existing dependencies, and disabled matrix dispatch. For the approved test or recovery partition, verify one complete nonempty Parquet partition and one complete nonempty matrix CSV partition for the expected source date. Compare the matrix schema and output row count with its input projection. |

## Deployment plan

```mermaid
flowchart LR
    A["Verify limits and qualify test data"]
    B["Deploy Andi API to Alpha"]
    C["Publish DI package and build Alpha job image"]
    D["Verify create, update, and size boundaries"]
    E["Promote and verify Andi API in staging, then production"]
    F["Promote matching DI job image"]
    G["Verify transfer and historical output"]
    A --> B --> C --> D --> E --> F --> G
```

1. **Preflight.** Verify the deployment sources, package version, actual MI3
   runtime image and target service route. Identify every enforcing request
   limit, allowed test skill and account, and rollout region. Verify the
   ingress behavior and environment approval owners before release.
2. **Alpha.** Deploy the exact Gallery candidate via its existing Alpha
   stage. Publish the candidate DI package to the test feed or use the
   approved equivalent. Build the DI job image and verify its package
   version and digest. Run the acceptance matrix against the test route and
   check the destination object. Exercise the existing historical copy and
   matrix flow with a qualifying isolated test partition when available.
3. **Staging.** Promote Gallery first. Confirm the target deployment and
   accepted request size through the staging ingress. Publish the immutable
   DI package and pin it in the DI release commit. Check the master run
   queued by the dependency merge. It can roll out Helm before the new
   image exists, so hold or exclude its early image rollout. Before creating
   the standard `airflow-images/*` tag, verify which stages and regions it
   would select and hold production gates. The tag build republishes
   `:latest`. Confirm live senders use pinned image versions, or verify
   that their receivers are ready before publishing any mutable tag. Verify
   the exact DI image digest and package in staging, and repeat the end-to-end upload and
   published-content check. Reuse existing Azure DevOps runs for the exact
   commit or tag, listed by queue time across all states.
   [Merge-run Helm stage](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/azure-pipelines.yml#L432-L448)
   [Image tag publication](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/azure-pipelines.yml#L310-L321)
4. **Production.** Promote the verified Andi Gallery release to US
   production first. Confirm the deployed API image and effective route
   contract. Then promote the DI image digest that passed staging. Verify
   the production MI3 task uses that digest and package.
   Carry the server-first order into every region where a consuming worker
   can send to an Andi endpoint. Release owners must confirm any region
   coverage beyond the US incident scope.
   [Gallery rollout pipeline](https://github.com/precisionlender/andi-gallery/blob/bebf6b80be35e5e3cb96cf0b226b2d885a057373/azure-pipelines.aks.yml)
5. **Proposed recovery.** Once both versions are live, use the existing
   validated August 31, 2026 CSV for the affected client only, subject to
   confirmation of the exact partition, its retained contents and the
   selected task instances. The Andi upload uses a date-independent active
   filename, `ca-by-bank-region.csv`. Verify the source date of the file
   currently active in Andi before replay. If the date is newer or unknown,
   stop before overwriting the file. An intentional overwrite needs an
   explicit decision and a verified restore plan for both the stored file
   and its search index. The validator archives the raw ZIP, so a fresh
   DAG run may skip. Prefer the original successful validation evidence
   and its date selection when still available, or a reviewed replay that
   explicitly supplies the date. Map the intended upload, historical copy
   and matrix tasks before clearing or triggering anything. Review fan-out
   to the other six historical copies and to internal, client and Snowflake
   tasks. Run the matrix after the expected Parquet partition exists, with a
   window that selects the August 31 source date. Verify the actual selected
   source and both stored outputs. If the exact replay is unavailable, stop
   at verified deployment and report the recovery dependency.
   [Active Andi filename](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/dags/precisionlender/dags/market_insights_3_raw_output.py#L459-L475)
   [Validator archive behavior](https://github.com/precisionlender/di-pipelines/blob/9490abc5792b0ac5e6ae3a04d7acf0eab7c61a0c/ds-jobs/src/datascience_jobs/jobs/dispatch/market_insights_3/client_specific_raw_output_validation_copy.py#L148-L169)

## Stop conditions and rollback

Stop promotion if the test route has a lower limit, multipart parsing fails,
indexing fails, stored data differs, resource use reaches an existing limit,
or the release cannot keep sender and receiver versions compatible. Keep the previous
DI image available. If the new sender causes a regression, restore the
previous DI image first. If Gallery must also roll back, restore its previous
image after the old sender is active. Record object versions and partition
state before any production replay. A version rollback does not restore
overwritten data. Any data restore uses the reviewed prior blob or partition
version and an exact target selection.

## Readiness and ownership

The accepted objective is the 200 MiB size contract and a separate Andi API
PR. The deployment plan assumes the API, shared client package and DI job
image use their current owned release paths. Andi Gallery and DI release
owners must confirm the runtime versions, route constraints, suitable Alpha
fixture, representative load and user acceptance owner before promotion.
The original incident log, exact replay task selection and current storage
state for the August 31 partition remain unverified. Production replay scope
and approval are pending. Written spec review precedes implementation.

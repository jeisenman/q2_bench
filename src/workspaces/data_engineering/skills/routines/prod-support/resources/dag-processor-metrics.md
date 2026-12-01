# Daily DAG processor observations

The report date is the scheduled 09:00 America/New_York date. Collect the
half-open window from 09:00 on the previous local calendar date through 09:00
on the report date. Resolve it once, then use the exact same boundaries for
both regional health reads, historical metric queries, and database records:

```bash
go run ./cmd/dag-processor-metrics window --date 2026-12-01
```

This example resolves 2026-11-30T14:00:00Z through 2026-12-01T14:00:00Z.
The old production-support 05:00Z operational-date boundary is not this
routine's window. At DST changes, adjacent 09:00 local boundaries are 23 or
25 hours apart. They still meet exactly, with no overlap or missing interval.
A delayed run keeps its scheduled boundary; it does not move the window to
its actual execution time. For a manual run, use the intended report date.

## Daily historical collector

Run the existing read-only `inspect_cluster_health` for US-01 and CA-02 using
the resolved window. Pass each structured JSON object to this local collector:

```bash
go run ./cmd/dag-processor-metrics collect-health \
  --date 2026-12-01 < var/prod-support/us-health.json
go run ./cmd/dag-processor-metrics collect-health \
  --date 2026-12-01 < var/prod-support/ca-health.json
```

The database defaults to ignored local state at
`var/prod-support/dag-processor.sqlite3`; `--db PATH` selects another local
file. The CLI needs Go and sqlite3. It retains no raw provider payloads,
credentials, or log content. Collection changes no production resources.

The current health `restart_count` spans current scheduler pods and counts
only each container's retained last termination. It is not processor-specific
or a complete historical count. `cumulative_restart_count` is not a window
count. `active_dag_count` and `dags_parsing_healthy` do not count processing
errors. The health collector therefore stores separate unknown observations
and evidence gaps, never zero counts inferred from those fields.

During the December 1 source check, KubePodInventory had no samples in either
region for the queried past day. ContainerLogV2 had no US samples and the CA
query timed out. This is missing data, not evidence of zero restarts or errors.
Both scheduler namespaces expose airflow-statsd on scrape port 9102 using
statsd-exporter v0.17.0. That is a current scrape discovery lead only: no
historical counter/label set, reset behavior, or full-window coverage has been
verified. Do not query a guessed counter or promote an empty result to zero.

To record known historical values, first verify an approved source, actual
processor selector, event/counter field, timestamp field, reset behavior, and
complete window coverage. Keep restart and processing-error evidence separate.
`kubectl logs --since-time`, previous logs, and current events can omit rotated
logs, deleted pods, and earlier attempts. Absence there cannot prove zero.

`record` accepts one reviewed JSON object on stdin. After an unavailable
regional health read, record explicit gaps instead of inventing a health object:

```json
{
  "date": "2026-12-01",
  "region": "US-01",
  "window_start": "2026-11-30T14:00:00Z",
  "window_end": "2026-12-01T14:00:00Z",
  "window_restarts": null,
  "dag_processing_errors": null,
  "restart_evidence": "",
  "error_evidence": "",
  "restart_gap": "No complete historical processor restart source.",
  "error_gap": "No verified full-window DAG-processing error source."
}
```

```bash
go run ./cmd/dag-processor-metrics record < var/prod-support/observation.json
go run ./cmd/dag-processor-metrics show --region US-01
go run ./cmd/dag-processor-metrics show --region CA-02
```

Known counts require their own approved evidence reference and an empty gap
note. Unknown counts require a gap note and no evidence reference. The CLI
validates the record; it cannot certify a caller's source or coverage claim.
Repeat writes upsert by report date and region. Unknown never erases known
values. Verified corrections replace old values without double counting.
Regional running totals sum known observations and remain null when none are
known. Unknown-day counts remain separate; totals with gaps are partial.
Missing dates are not synthesized as zero days.

## Separate current processor snapshot

The following exact labels and container name were verified in both regional
pod inventories: component=dag-processor, release=airflow, container
dag-processor. The dag-sync sidecar is excluded. The supported snapshot path
makes one bounded read in the region's fixed verified context:

```bash
go run ./cmd/dag-processor-metrics snapshot --date 2026-12-01 --region US-01
go run ./cmd/dag-processor-metrics snapshot --date 2026-12-01 --region CA-02
```

The underlying read is `kubectl --context l3-us01 --namespace scheduler get
pods --selector component=dag-processor,release=airflow --output json`; CA uses
l3-ca02. No kube context switch or resource mutation occurs. To reuse an
already captured regional pod-list JSON without another read, add
`--pod-file PATH`. Its filesystem modification time is the capture time; use
only an actual retained capture whose time and regional source are known.

The snapshot retains each identified processor pod's current restartCount,
last attempt start/finish/reason, and current start time. Its sum is only for
currently visible processor containers. Missing pods/statuses keep the sum
unknown. A second field counts retained last terminations inside the report
window as an observed minimum. A minimum of zero means no retained matching
event, not a verified historical zero. Error termination reasons are not a
DAG-processing error count. Neither snapshot field enters daily running totals.
The local snapshot is replaced by newer evidence for the same date/region.

```bash
go run ./cmd/dag-processor-metrics snapshot-show --date 2026-12-01 --region US-01
```

State the observation time, scope, and missing historical coverage in the
complete report. Distinguish current cumulative counters, retained prior-attempt
evidence, and unknown historical totals. Do not include raw provider payloads
or internal execution metadata in a human-facing message.

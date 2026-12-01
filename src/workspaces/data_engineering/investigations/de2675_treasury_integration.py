# Databricks notebook source
# MAGIC %md
# MAGIC # DE-2675 · Treasury account coverage
# MAGIC Run the three opportunity jobs with intercepted uploads. Then compare the populated share of
# MAGIC `CoreBillableGroupAccountId` in two existing RA sandbox exports. The charts describe those
# MAGIC exports. They cannot attribute a difference to the opportunity jobs.
# MAGIC
# MAGIC Select before and after exports for the same client and comparable input window. Confirm
# MAGIC which version produced each export before submission. A change in row count changes the
# MAGIC denominator. This comparison measures rows, not distinct accounts or matched-account changes.

# COMMAND ----------

import re

for name in ("before_folder", "after_folder"):
    dbutils.widgets.text(name, "")


def snapshot_folder(parameter: str) -> str:
    """Accept a single named child of this client's RA sandbox."""
    folder = dbutils.widgets.get(parameter)
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._= -]*", folder):
        raise ValueError(f"Set {parameter} to one exact RA run folder name.")
    return folder


before_folder = snapshot_folder("before_folder")
after_folder = snapshot_folder("after_folder")
if before_folder == after_folder:
    raise ValueError("Select two distinct exports for before and after.")

# COMMAND ----------

# MAGIC %run "/Shared/Packages/Integration-Testing-Path-Helpers"

# COMMAND ----------
# MAGIC %md
# MAGIC ## Scoped integration checks
# MAGIC Supply the SHA-256 of the reviewed DE-2675 archive in the `archive_sha256` widget.
# MAGIC The three jobs read staging DataMart inputs. The helper intercepts their uploads.
# MAGIC Each job reads existing staging inputs. The intercepted output from one job is not
# MAGIC written or passed to the next job. The RA snapshot comparison is separate.

# COMMAND ----------
from hashlib import file_digest
from pathlib import Path
import sys
from uuid import UUID

from pyspark.sql import DataFrame

JIRA_TICKET = "DE-2675"
dbutils.widgets.text("client_id", "")
CLIENT_ID = str(UUID(dbutils.widgets.get("client_id")))
WINDOW_START = "2023-02-01T05:00:00Z"
STAGING_HOST = "pladls2usdatamartprodt"
ARCHIVE = Path(f"/dbfs/FileStore/jars/000_datascience_jobs-{JIRA_TICKET}.zip")
JOB_REFERENCES = (
    "datascience_jobs.jobs.data.opportunities.opportunity_treasury_acquisition.OpportunityTreasuryAcquisition",
    "datascience_jobs.jobs.data.quadrants.opportunity_quadrants.OpportunityQuadrants",
    "datascience_jobs.jobs.reports.opportunity_level.opportunity_save_history_report.OpportunitySaveHistory",
)

dbutils.widgets.text("archive_sha256", "", "Reviewed archive SHA-256")
expected_archive_sha256 = dbutils.widgets.get("archive_sha256").strip().lower()


def verify_archive() -> None:
    """Verify the reviewed archive before importing ticket code."""
    if not re.fullmatch(r"[0-9a-f]{64}", expected_archive_sha256):
        raise ValueError(
            "Supply the reviewed archive SHA-256 before running integration checks."
        )
    if not ARCHIVE.is_file() or Path(get_import_path(JIRA_TICKET)) != ARCHIVE:
        raise RuntimeError("The helper did not resolve the expected DE-2675 archive.")
    with ARCHIVE.open("rb") as archive_file:
        if file_digest(archive_file, "sha256").hexdigest() != expected_archive_sha256:
            raise RuntimeError(
                "The DE-2675 archive differs from the reviewed artifact."
            )


verify_archive()
for module_name in tuple(sys.modules):
    if module_name == "datascience_jobs" or module_name.startswith("datascience_jobs."):
        del sys.modules[module_name]
update_python_path(archive_path=str(ARCHIVE))

# COMMAND ----------
# MAGIC %run "/Shared/Packages/mock-job-running-environment"

# COMMAND ----------
# MAGIC %run "/Shared/Packages/Integration-Testing-Global-Vars"

# COMMAND ----------

# Use the pinned archive's reviewed helper implementation.
from datascience_jobs.utils.integration_test_helpers import (
    FakeActivityContextResource,
    run_integration_test,
)


def check_job(job_reference: str) -> dict:
    """Run one job with intercepted uploads and return its output row count."""
    module, name = job_reference.rsplit(".", 1)
    # The integration helper appends "t" to the base host for staging.
    settings = dict(DEFAULT_ACTIVITY_CONTX_KWARGS, host_name=STAGING_HOST[:-1])
    resource = FakeActivityContextResource(**settings)
    if resource.domain != "dfs.core.windows.net":
        raise ValueError("Verify the staging storage domain before submission.")
    runner = run_integration_test(
        {
            "jira_ticket": JIRA_TICKET,
            "job_reference": job_reference,
            "activity_parameters": {
                "name": name,
                "targetClientId": CLIENT_ID,
                "windowStart": WINDOW_START,
            },
        },
        fake_activity_context_resource=resource,
        spark=spark,
        env="staging",
        return_kls=True,
        should_print_logging=False,
        should_print_src=False,
    )
    if type(runner).__module__ != module or type(runner).__name__ != name:
        raise RuntimeError(f"Unexpected runner for {name}.")
    if resource.host_name != STAGING_HOST or "upload" not in vars(runner):
        raise RuntimeError(
            f"Verify the staging target and intercepted upload for {name}."
        )
    if hasattr(runner, "integration_test_setup"):
        runner.integration_test_setup()
    try:
        intercepted = runner.run()
    except SystemExit as exc:
        raise RuntimeError(
            f"{name} exited before returning an intercepted output."
        ) from exc
    if not isinstance(intercepted, dict) or len(intercepted.get("args", ())) != 1:
        raise RuntimeError(f"{name} did not return the expected intercepted uploader.")
    outputs = intercepted["args"][0].outputs_meta_data
    if len(outputs) != 1:
        raise RuntimeError(f"{name} returned an unexpected number of output datasets.")
    frame = next(iter(outputs.values())).df
    if not isinstance(frame, DataFrame):
        raise TypeError(f"{name} did not return a Spark DataFrame.")
    return {"job": name, "output_rows": frame.count()}


integration_rows = [check_job(reference) for reference in JOB_REFERENCES]
display(spark.createDataFrame(integration_rows))

# COMMAND ----------

# MAGIC %md
# MAGIC ## Compare the two RA exports
# MAGIC The denominator includes every parsed data row. A populated ID has at least one
# MAGIC non-whitespace character. An empty export has no population rate. A missing column
# MAGIC or unreadable file stops the comparison.

# COMMAND ----------

import json

from pyspark.sql import functions as F

base = (
    "abfss://datalake@pladls2uspreprod.dfs.core.windows.net/"
    f"ClientData/Client={CLIENT_ID}/RASandbox/Data"
)
field = "CoreBillableGroupAccountId"


def measure_export(label: str, folder: str) -> dict:
    """Return one aggregate record from one exact CSV."""
    path = f"{base}/{folder}/DatabaseOutput/dbStagingCoreTreasuryAccounts.csv"
    frame = spark.read.options(header=True, inferSchema=False, mode="FAILFAST").csv(
        path
    )
    if field not in frame.columns:
        raise ValueError(f"{label} export does not contain {field}. Verify the schema.")
    totals = frame.agg(
        F.count("*").alias("total_rows"),
        F.count(F.when(F.col(field).rlike(r"\S"), 1)).alias("populated_rows"),
    ).first()
    return {"label": label, **totals.asDict()}


summary_rows = [
    measure_export("Before", before_folder),
    measure_export("After", after_folder),
]

# COMMAND ----------

import matplotlib.pyplot as plt

labels = [row["label"] for row in summary_rows]
totals = [row["total_rows"] for row in summary_rows]
populated = [row["populated_rows"] for row in summary_rows]
rates = [
    100 * count / total if total else None for count, total in zip(populated, totals)
]
change_pp = None if None in rates else round(rates[1] - rates[0], 2)

comparison = [
    (label, total, count, rate)
    for label, total, count, rate in zip(labels, totals, populated, rates)
]
display(
    spark.createDataFrame(
        comparison,
        "snapshot string, total_rows long, populated_rows long, populated_pct double",
    )
)

fig, (counts_ax, rate_ax) = plt.subplots(1, 2, figsize=(10, 4))
counts_ax.bar(labels, populated, color="#176B87", label="Populated")
counts_ax.bar(
    labels,
    [t - n for t, n in zip(totals, populated)],
    bottom=populated,
    color="#D1D9DE",
    label="Missing or blank",
)
counts_ax.set(title="Treasury account rows", ylabel="Rows")
counts_ax.legend(frameon=False)
rate_ax.set(
    title="Rows with a billable group account ID",
    ylabel="Percent of rows",
    xticks=[0, 1],
    xticklabels=labels,
    xlim=(-0.6, 1.6),
    ylim=(0, 110),
)
for index, rate in enumerate(rates):
    if rate is None:
        rate_ax.text(index, 3, "N/A · no rows", ha="center")
    else:
        rate_ax.bar(index, rate, color="#176B87")
        rate_ax.text(index, rate + 2, f"{rate:.1f}%", ha="center")
fig.tight_layout()
display(fig)
plt.close(fig)

# COMMAND ----------

dbutils.notebook.exit(
    json.dumps(
        {
            "intercepted_jobs": integration_rows,
            "snapshots": summary_rows,
            "coverage_change_percentage_points": change_pp,
            "comparison_status": "measured"
            if change_pp is not None
            else "unverified_empty_export",
        },
        allow_nan=False,
    )
)

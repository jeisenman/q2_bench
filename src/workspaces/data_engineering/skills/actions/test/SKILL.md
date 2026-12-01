---
name: test
description: Qualify source data and validate data-engineering changes through bounded Alpha runs, scoped Airflow reruns, or Databricks branch comparisons. Use to plan test evidence, run approved validation, or prepare PR test results.
---

# Test

Choose the procedure that matches the task.

| Task | Procedure |
| --- | --- |
| Plan test data or coordinate an Alpha validation loop | [Alpha test procedure](procedure.md) |
| Find qualifying inputs or compare branch results on Databricks | [Data selection and Databricks validation](references/data-validation.md) |
| Verify new or changed fields in a deployed Alpha branch and rerun affected consumers | [Alpha field validation](references/alpha-field-validation.md) |

Qualify data before development and deployment. During discovery, use
read-only evidence. For a repeated loop, confirm the numeric objective, changed
behavior, components and dependencies, required connections, and agreed limits
with the user.

Use `deploy` for deployment scope, approvals, execution, retries, and
completion evidence. Begin deployed-code validation after all required stages
succeed for the exact commit. Preserve separate evidence for test data,
execution, results, and regressions.

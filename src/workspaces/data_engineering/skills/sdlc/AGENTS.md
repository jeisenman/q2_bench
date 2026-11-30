# SDLC workflow architecture

## Purpose

These harness skill contracts describe an SDLC factory and its stage roles.
They do not implement an autonomous agent runtime. The harness invokes skills
and owns any iteration. Every stage can be called independently.

## Dependencies

Workflow stages may call existing workspace skills and the reusable actions in
`src/workspaces/data_engineering/skills/actions/`. They must resolve a skill
before calling it and report missing capabilities. They must not duplicate or
replace an existing skill. External systems, including Jira and Slack, require
the appropriate connected tools and authorization.

## Workflow

Ticket intake and repository/harness discovery inform Grill with Docs.
Discovery retains question-led research plans under the workspace's
`investigations/` tree. Each plan maps symptoms to competing causes, bounded
evidence collection, notebook sources when needed, and candidate solutions.
Each plan records required connections with their purpose and capability status,
and an evidence ledger with source pins and bounded reproduction steps.
It routes evidence collection through canonical skills and connected read
tools; discovery does not trigger remediation or deployment.
Discovery traces adequate test data through lineage, upstream jobs, Contx,
Azure, and live Alpha Airflow timing. Grilling includes that evidence path and
any approved fixture-generation or file-replacement/restore plan in the spec.
Grilling records decisions as they are reached and produces a reviewed spec.
Implementation follows that spec while optional architecture teaching runs
alongside it. The `sdlc-test` skill owns the bounded Alpha loop and test evidence; `code-test`
provides data qualification and validation, while `deploy` owns deployment.
Testing uses the agreed before/after plan, current Alpha coordination, and a
reviewed isolated kubectl/job execution plan. Review examines the
resulting change and evidence. Code review selects repository-specific questions
from `code-review/references/repository-checklist.md`, supported by the scoped
GitHub discussion dataset under `../../jordan/`. The harness assigns five related
questions per agent batch and closes one batch before starting the next. Each
selected question records its evidence and outcome; historical feedback does
not establish a current defect or waive an acceptance criterion.
PR preparation follows passing criteria and
explicit push authorization. PR preparation uses the current repository template
and the evidence-backed history under `../../jordan/`, with candidate ticket
associations kept separate from verified references. Completion notification is
a separate authorized action. A changed scope or failed criterion returns to the relevant stage.

## Scaffold status

Stage documents are contracts and open design points, not operational
implementations. Do not claim a stage ran unless its evidence is available.

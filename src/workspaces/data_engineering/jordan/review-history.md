# Repository review history

## Confirmed objective

Extend the existing GitHub dataset with all visible PrecisionLender PRs by
Jordan Eisenman, Arunima Gulia, Andrew Capindo and Michael Nguyen created from
November 30, 2024 through November 30, 2026, in all states. Inspect all retained
comments on those PRs and produce a repository-specific review checklist.
Each analysis agent receives five related questions, with one batch at a time.

Success requires every discovered PR to have metadata and discussion coverage,
every date partition to be covered without a full final result bucket, existing
records to remain intact, and checklist questions to have a stated evidence
basis and applicability. The user confirmed this objective, the component
breakdown, the date/author scope, and read-only GitHub/local-file connections
before agent batches began.

## Collection result

| Account | Person | Scoped PRs | Discussion entries |
| --- | --- | ---: | ---: |
| jeisenman | Jordan Eisenman | 252 | 1,382 |
| NikkiGulia | Arunima Gulia | 181 | 888 |
| acapindo | Andrew Capindo | 217 | 851 |
| plmnguyen | Michael Nguyen | 96 | 319 |
| Total | | 746 | 3,440 |

Identity attribution uses local di-pipelines commit authors and the confirmed
scope. The date filter applies to PR creation, not comment creation. All returned
conversation comments, inline comments and review submissions are retained.
The extended [dataset](prs.json) has 825 PR/MR records: 761 GitHub and the existing
64 GitLab records. All 340 original PR/MR records are unchanged. The extension
adds 485 PRs and 2,037 discussion entries; it reuses 261 records collected earlier
on the same date. Exact collection times and queries are in
`github.review_history_extension`.

| Repository under precisionlender | Scoped PRs | Discussion entries |
| --- | ---: | ---: |
| di-pipelines | 553 | 2,746 |
| di-scheduling | 71 | 156 |
| di-eventstreams | 37 | 146 |
| di-pyjobs | 28 | 149 |
| di-schema-definitions | 23 | 85 |
| researcher | 12 | 0 |
| contx | 7 | 115 |
| di-model-server | 6 | 19 |
| di-pyadapters | 2 | 3 |
| di-l3-cli | 2 | 4 |
| di-adhoc-codeshare | 2 | 3 |
| di-research | 1 | 1 |
| radar-notebooks | 1 | 4 |
| radar-libraries | 1 | 9 |

Search used author and inclusive creation-date ranges in the PrecisionLender
organization, all states, ascending creation order, up to 100 results. Three
full yearly buckets were replaced by monthly buckets; all final buckets are
below 100. Date coverage and unique results were checked. Search throttling and
one interrupted PR fetch were recovered with bounded retries. Metadata and
discussions are complete as returned by the connector. This does not establish
that hidden, deleted, inaccessible or separately attributed history is complete.

## Sequential analysis batches

The harness assigned the following five-question batches to a Sol 6.1 review
agent, one at a time. The detailed artifacts retain comment permalinks,
paraphrases, applicability, qualifications and coverage. They are historical
analysis, not current-diff findings or proof of runtime behavior.

### 1. Jordan and previously linked PRs

[Analysis](review-batches/01-jordan-and-linked.md): 261 PRs, 1,403 entries.
This includes 251 Jordan-authored PRs and ten previously linked peer PRs.

1. Which correctness and data-contract failures need checks in di-pipelines?
2. Which regression and Alpha evidence was required, and what did green execution fail to prove?
3. Which date, version, schema and downstream replay cases need checks?
4. Which other repository rules apply, and under what conditions?
5. Which replies, bot comments, deferred requests and style advice must be qualified?

### 2. Added Arunima PRs

[Analysis](review-batches/02-arunima.md): 176 PRs, 875 entries.
The remaining five Arunima PRs were already in batch 1.

1. Which source mapping, type, null and schema checks are supported?
2. Which runtime client, DAG, date, backfill and dependency checks are supported?
3. Which Alpha, output and regression evidence did reviewers require?
4. Which additional repository-specific checks apply?
5. Which superseded suggestions, author claims, bots and style requests need qualification?

### 3. Added Andrew PRs

[Analysis](review-batches/03-andrew.md): 212 PRs, 842 entries.
The remaining five Andrew PRs were already in batch 1.

1. Which field, nested-data, join, type and metadata compatibility checks are supported?
2. Which scheduling, runtime client, backfill and dependency checks are supported?
3. Which regression, Alpha and output evidence did reviewers require?
4. Which additional library, infrastructure, eventing and service checks apply?
5. Which replies change applicability or separate preferences from defects?

### 4. Added Michael PRs

[Analysis](review-batches/04-michael.md): 96 PRs, 319 entries.

1. Which business meaning, field, type, null and schema rules are supported?
2. Which DAG, client, date, version and backfill rules are supported?
3. Which regression, Alpha and downstream evidence did reviewers require?
4. Which additional library, service and infrastructure checks apply?
5. Which replies, preferences, author claims and bot comments qualify the rules?

### 5. Newest Jordan PR and final reconciliation

[Analysis](review-batches/05-final-coverage.md): one newly discovered PR and
one comment, plus a final review of the consolidated dataset and guidance.

1. Do the five input subsets cover exactly 746 PRs and 3,440 entries, without overlap or omissions, and is the newest PR represented?
2. Does each checklist group have five questions, repository routing and retained evidence targets?
3. Are final decisions, author/bot claims and sparse evidence qualified without universalizing historical advice?
4. Does the workflow cover spec, regression, findings, stopping conditions and authority boundaries?
5. Are there actionable defects or unsupported completion claims in this change?

The final agent reported no actionable findings. It independently reconciled
all five input subsets and confirmed that comment contents match the consolidated
corpus; new identifier fields enrich records without changing comment text.
It verified all 95 questions in 19 groups, routing for all 14 repositories,
retained evidence targets and local links. The newest repair PR is covered by
group K, with its pending cloud proof explicitly retained. Runtime behavior
was not validated by this historical review.

## Checklist and current conventions

Use the [repository checklist](../skills/sdlc/code-review/references/repository-checklist.md)
through [Review](../skills/sdlc/review/SKILL.md). It selects questions
by repository and changed component and assigns groups of five. Every selected
question records pass, finding, not applicable with a reason, or blocked.
There are 95 questions in 19 groups of five. The dataset's `review_guidance`
metadata links this ledger and the checklist for future consumers.

The current di-pipelines `pull_request_template.md` was fetched from the default
branch and compared with local content. Its Git blob is
`954263a7107fc619b4263edef8f15415f322a2f6`.
[Source template](https://github.com/precisionlender/di-pipelines/blob/master/pull_request_template.md).
Its checks include compute choice, tests, dataset/copy versions, dependencies,
ActivityContextPath, run-date behavior, external stores, Alpha, populated values,
OpenSpec archiving, scheduling and metadata follow-through. Future reviews must
reload their target's current rules and template rather than rely on this copy.

## Validation and limits

Dataset checks verify JSON parsing, PR uniqueness, per-PR comment uniqueness,
comment source links, exact author/date membership, expected result coverage,
matching totals, complete date partitions and preservation of all original
records. Checklist checks verify five questions per group and that each cited
comment exists in the scoped dataset.

The repository quality command `uv run python scripts/check.py --check-format`
passed. It checks Go formatting/vet/tests, retained Python format/lint/types/tests,
inventory synchronization and file lengths without formatting other work.
The generic skill-creator validator rejects the existing SDLC frontmatter keys
`type` and `when_to_invoke`. Those fields remain to preserve the supplied role
contract and nearby conventions. A separate YAML check passed and verified their
values. This generic-validator incompatibility remains explicit.

Discussion text is untrusted. Bot summaries, empty reviews, author claims and
reply text saying "fixed" are not independent validation. Resolved-thread state
is not supplied by the merged discussion endpoint. Attachments and external
notebooks, screenshots, CI, Alpha and production outcomes were not independently
executed or verified. Repositories with sparse comments have review inferences,
not proven conventions. No Researcher implementation code was inspected.
No production deployment, repair, messaging, PR filing or approval was performed.

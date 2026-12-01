# Workspace cleanup plan

Status: completed November 24, 2026, after explicit user approval.

## Scope

- Audit root: `~/ra/`.
- Preserve all primary checkouts and all local branches. Do not re-clone.
- Preserve ongoing platform documents, skills, dashboard, and integration test.
- Preserve ignored configuration, credentials, local environments, and caches.
- Remove only the clean linked worktrees listed below using Git.
- Recheck each target immediately before removal; stop if its state changed.
- Archive the listed older untracked reports outside `~/ra/` before removing them.

## Audit summary

- Repositories inspected: 60.
- Clean linked worktrees proposed for removal: 55.
- Dirty or locked linked worktrees found: none.
- Primary checkout with changes: `qtwo_bench`; preserve these changes.
- Five repositories have commits absent from local remote-tracking refs.
  This does not prove those commits are absent from the current remote.
  Preserving primary checkouts and branch refs preserves those commits.

## Removed linked worktrees

| Repository | Linked worktree path | Branch | Reason |
| --- | --- | --- | --- |
| contx | `~/ra/worktrees/contx/DE-3041` | `DE-3041` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/170a` | `detached` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/assumption-sets-copy-timeout` | `assumption-sets-copy-timeout` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/augment-resources` | `augment_resources` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/augment2` | `augment2` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/bkufix` | `bkufix` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/DE-3042` | `DE-3042` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/DE-3347` | `RA-3612` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/di-pipelines-621-spread-guidance` | `enable-621-spread-guidance` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/di-pipelines-cmm-month-dedup-20261116` | `cmm-remove-redundant-month-dedup-20261116` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/di-pipelines-cmm-relationships-20261116` | `cmm-relationships-integration-20261116` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/di-pipelines-provisioning-release` | `release/provisioning` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/experiment-d2p-forward` | `experiment-d2p` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3544` | `RA-3544` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3544-explore` | `RA-3544-explore` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3582` | `RA-3582` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/ra-3608` | `RA-3608` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3608-fix-8` | `RA-3608-fix-8` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3608-fix3` | `RA-3608-fix3` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3609` | `RA-3609` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3611` | `RA-3611` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3613` | `RA-3613` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3614` | `RA-3614` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3614-pyjobs-version` | `RA-3614-pyjobs-version` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3617-oom` | `RA-3617-oom` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3622` | `RA-3622` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3626` | `RA-3626` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/RA-3647` | `RA-3647` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/resource-sizing-20261022` | `research/resource-sizing-20261022` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/wells-cafs-read-timeout` | `RA-3014` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/wf_product_mapping` | `wf_product_mapping` | Clean; user requested removal of existing linked worktrees |
| di-pipelines | `~/ra/worktrees/di-pipelines/wfb-dv-breakdown-timeouts` | `RA-3608-fix2` | Clean; user requested removal of existing linked worktrees |
| di-pyjobs | `~/ra/worktrees/di-pyjobs/augment-resources` | `augment_resources` | Clean; user requested removal of existing linked worktrees |
| di-pyjobs | `~/ra/worktrees/di-pyjobs/RA-3608` | `RA-3608` | Clean; user requested removal of existing linked worktrees |
| di-pyjobs | `~/ra/worktrees/di-pyjobs/RA-3608-adls-timeout` | `RA-3608-adls-timeout` | Clean; user requested removal of existing linked worktrees |
| di-pyjobs | `~/ra/worktrees/di-pyjobs/RA-3614` | `RA-3614` | Clean; user requested removal of existing linked worktrees |
| di-pyjobs | `~/ra/worktrees/di-pyjobs/RA-3622` | `RA-3622` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/attack-vector` | `attack-vector` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/augment-resources` | `augment_resources` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/bankunited-production-database` | `codex/bankunited-production-database` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/bku-fix` | `bku-fix` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/DE-3041-2` | `DE-3041-2` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/hotfix-stage-prod` | `hotfix-stage-prod` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/prometheus-deployment-access` | `prometheus-deployment-access` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/prometheus-pod-metrics` | `prometheus-pod-metrics` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/prometheus-recovery` | `prometheus-recovery` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/prometheus-staging-deployment` | `prometheus-staging-deployment` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/ra-3614-minimal` | `codex/ra-3614-minimal` | Clean; user requested removal of existing linked worktrees |
| di-scheduling | `~/ra/worktrees/di-scheduling/ra-3614-wal-cleanup` | `codex/ra-3614-wal-cleanup` | Clean; user requested removal of existing linked worktrees |
| qtwo_bench | `~/ra/worktrees/qtwo_bench/anthropic-super-powers-be4cf0` | `claude/anthropic-super-powers-be4cf0` | Clean; user requested removal of existing linked worktrees |
| qtwo_bench | `~/ra/worktrees/qtwo_bench/data-lineage-frontend-84f808` | `claude/data-lineage-frontend-84f808` | Clean; user requested removal of existing linked worktrees |
| qtwo_bench | `~/ra/worktrees/qtwo_bench/days-off-since-q2-06a856` | `claude/days-off-since-q2-06a856` | Clean; user requested removal of existing linked worktrees |
| qtwo_bench | `~/ra/worktrees/qtwo_bench/postgres-18-upgrade-analysis-f289ee` | `claude/postgres-18-upgrade-analysis-f289ee` | Clean; user requested removal of existing linked worktrees |
| qtwo_bench | `~/ra/worktrees/qtwo_bench/semantic-main` | `main` | Clean; user requested removal of existing linked worktrees |
| the-semantic | `~/ra/worktrees/the-semantic/scaffold-mvp` | `scaffold-mvp` | Clean; user requested removal of existing linked worktrees |

## Older untracked reports to archive and remove

- `outputs/merged-pr-history/merged-pr-history-deeper-review.xlsx`
- `outputs/merged-pr-history/merged-pr-history-deeper-review.xlsx.inspect.ndjson`
- `outputs/merged-pr-history/merged-pr-history.xlsx`
- `outputs/merged-pr-history/merged-pr-history.xlsx.inspect.ndjson`

All other current untracked files are ongoing platform work and are preserved.
All four report files have byte-for-byte verified backups at
`~/.codex/backups/ra-cleanup/2026-11-24/old-reports/`.
The four original reports were removed after their backups were verified.

## Verified result

- Removed all 55 approved linked worktrees using `git worktree remove`.
- No registered linked worktrees remain under `~/ra/` in the audited repositories.
- All 60 primary checkouts remain present; no repository was re-cloned.
- Every local branch reference is unchanged.
- Ongoing platform files are byte-for-byte unchanged by cleanup.
- Preserved 121 ignored entries from 32 worktrees by moving them outside
  `~/ra/` before removal. This includes ignored configuration and generated
  local assets; their original relative paths are retained under
  `~/.codex/backups/ra-cleanup/2026-11-24/ignored-worktree-files/`.
- The private cleanup journal is in the same backup directory. It records
  source and backup paths without copying credential values into this report.

## New layout

Future ticket worktrees use `~/ra/<repository>/.worktrees/<ticket-key>`.
No ticket was supplied, so this cleanup does not create a new ticket checkout.
The [ticket checkout procedure](../src/workspaces/data_engineering/skills/resources/actions/ticket/references/worktree.md) defines creation and reuse. Do not convert linked
worktrees into fresh clones or delete primary repositories as part of cleanup.

# Archived DE skill installations

The user requested archiving the 18 imported Data Engineering skills from Codex
and Claude installations under `~/ra/` and the global skill folders.

Seventy matching installations were archived on November 24, 2026, including
local variants, supporting assets, two incomplete folders, and two dangling
symlinks. Unrelated skills and the 18 canonical DE source directories remain.
No matching installations remain in the scanned active locations.

The recoverable archive is in the separate local application repository:

`~/ra/de_harness/skill-archive/2026-11-24T21-01-11.643Z/`

Its `manifest.json` records source paths and integrity evidence. `RESTORE.md`
explains recovery. Canonical snapshots, verified backups, and recoverable
originals are retained. This local archive is ignored by Git.

`harness-installations.json` explicitly declares Codex and Claude installations
archived. The KPO metadata check still validates canonical source assets. It
requires archived mirrors to remain absent and rejects reintroduced copies.

The DE Harness website continues to read canonical skills from
`src/workspaces/data_engineering/skills/`. Archiving harness installations does
not delete these sources or change tool definitions.

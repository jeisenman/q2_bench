---
name: daily-career-routine
description: Support the existing daily career challenge and reflection schedules for qtwo_bench.
---

# Daily career routine

Use this skill in the qtwo_bench checkout when the user asks about the daily
career challenge, reflection, run status, or daily chat. The desktop has two
active local schedules:

| Schedule | Time | Behavior |
| --- | --- | --- |
| Daily career competency challenge | 9:00 AM Eastern | Selects and saves one competency for the Eastern calendar date, then displays the challenge. |
| 4:30 PM competency reflection | 4:30 PM Eastern | Asks how the user improved on the same day's saved competency. |

The schedules call `go run ./cmd/serr-career challenge` and `reflect`. The
challenge command selects from the program's competency list and saves the
choice under `$CODEX_HOME/career-competency/daily-choices/`; the default
Codex home is `~/.codex`. Both commands use the same Eastern calendar date.
The afternoon command reports when the morning choice is missing or invalid.
Do not choose a different competency or silently create a choice during
reflection.

## Procedure

1. Use the user's request to choose one bounded action. Do not create, edit,
   pause, or duplicate the existing schedules.
2. To show today's challenge when needed, run:

   ```bash
   go run ./cmd/serr-career challenge
   ```

   This reuses today's saved competency or selects and saves one if it is
   missing. To show today's reflection prompt, run:

   ```bash
   go run ./cmd/serr-career reflect
   ```

   This reads today's saved choice and does not create one.
3. For status of both scheduled runs, use the read-only verification mode:

   ```bash
   bc serr run-now --verify-only
   ```

   It checks that today's two native schedule runs completed and used the same
   competency. Report the plain-language result. Do not show scheduler
   metadata or raw history.
4. If the user asks to open or inspect the daily project chat, use
   `bc serr daily open` or `bc serr daily table`. Opening may create today's
   durable project chat. The table reads saved date-to-chat assignments.
5. Run a schedule immediately only when the user explicitly asks. `bc serr
   run-now` dispatches both existing jobs; `bc serr run-now --job challenge`
   or `--job reflect` dispatches only the selected job. These commands cause
   new Codex runs and may update local schedule state temporarily. Do not run
   them for a status check.

Keep the response to the challenge, reflection, or verification result the
user requested. Do not expose run identifiers, raw scheduler history, or
internal execution metadata.

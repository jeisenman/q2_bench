# Alpha coordination

## Where to check

DE coordinates Alpha use in the daily **Deployments/Alpha Usage** thread in
[#data-internal](https://precisionlender.slack.com/archives/C0429GMCBKR),
channel ID `C0429GMCBKR`. Discover the newest relevant parent message each
time; do not reuse a historical thread as the current reservation.

Use Slack public search for `alpha` or `"Deployments/Alpha"`, filtered to
that channel and sorted newest first. Read the full thread, including all
reply pages, and inspect newer Alpha messages outside the thread for
claims, releases, or handoffs. Use the deployment date in America/New_York.
Do not substitute the application team's separate Alpha status channel.

## Before each deployment

1. Resolve the current coordination thread and read its latest replies.
2. Check whether another person claims Alpha or reports active testing.
   A claim without an explicit release or handoff remains unresolved.
3. If another person is using Alpha, pause the deployment and report who,
   when, and the thread link. Do not overwrite their deployment.
4. If there is no current thread, the last claim is stale or ambiguous,
   Slack is unavailable, or the replies are incomplete, report availability
   as unknown. Do not equate silence, a new date, or a successful API read
   with an available environment. Obtain an explicit availability or handoff
   confirmation before deployment.
5. When availability is established, record the thread link, check time,
   and evidence in `deployment.md`. Re-read immediately before submitting
   each deployment or releasing a pending Alpha approval that can change
   the environment, including every authorized loop iteration. If the
   evidence changes, pause.

The Slack check is a coordination check, not an atomic environment lock.
Deployment permission does not supersede another person's reservation.
Read Slack by default. Do not post a reservation, handoff request, or release
unless the user explicitly authorizes Slack messages. If a message is needed,
prepare its text and destination for the user.

## Retained approval

A user-approved Alpha deployment may be repeated when the user explicitly
requests a loop within the recorded ticket scope. Keep the same environment,
authorized branch, components, required checks, and stopping conditions.
Resolve and record the exact commit and required stages on each iteration.
Do not ask again only because a new in-scope commit needs deployment.
Verify every pipeline gate belongs to that iteration and the approved scope.
Production and unrelated work are excluded.

Pause on occupied or unknown Alpha availability, missing permissions,
scope changes, the agreed stop condition, or withdrawn approval. A failed
validation requires an evidenced fix before another mutating attempt;
retained approval is not permission for unbounded retries. A PR requires
all agreed success criteria to pass.

## Discovery evidence, not current availability

On November 24, 2026, the newest matching thread found was
[Deployments/Alpha Usage 11/23](https://precisionlender.slack.com/archives/C0429GMCBKR/p1795450660939039).
Arunima Gulia claimed Alpha at 11:17 a.m. Eastern on November 23.
The complete thread contained no release, and the recent channel search
found no newer Alpha coordination message. Availability was **unknown**,
not confirmed free. Always perform a fresh check before deployment.

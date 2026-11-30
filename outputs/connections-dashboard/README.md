# Local connections dashboard mock

This buildless dashboard displays saved connection evidence from November 24,
2026. Filters, search, and evidence panels work locally. It has no live probes,
credential handling, authentication controls, or remote mutations.

From this directory, run `go run server.go`, then open
<http://127.0.0.1:4173/harness.html>. The server binds only to loopback and
serves only the three dashboard assets. Stop it with Ctrl+C.

The optional font stylesheet uses Google Fonts; system fonts are the fallback.
No connection results are sent to external services. The mock includes known
verification limits and does not treat identity or browser checks as proof of
dataset or API permissions. Snowflake is one unavailable service entry, rather
than three claims of separate environment tests.

Storage account definitions were checked against `di-scheduling` under
`Deployment/ContxMetadata/{alpha,staging,production}/datastores.json`.
The evidence panel names the exact datastore instance and source location.
These are shared internal data mart mappings, not universal client datastore
defaults. Client and shared group precedence must be resolved for each request.
Staging's corrected account has no retained successful connection check.
Storage has three environments: Alpha, staging, and production. Production
has separate US and Canada targets. No separate development storage row is
included. No secrets or credential references are copied from the metadata
files into this mock.

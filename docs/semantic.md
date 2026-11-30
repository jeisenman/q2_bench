# The Semantic separate repository

The Semantic desktop research application moved from `apps/the-semantic/` to
the separate local Git repository [../../semantic/](../../semantic/README.md)
on November 24, 2026. The older `../the-semantic` checkout was left unchanged.

Semantic owns its Rust CLI/MCP, TypeScript desktop/runtime, Python MLflow API,
contracts, tests, and research skill. Copied source and instructions are designed
for that repository. There is no qtwo_bench package or source-tree dependency.
Run `node scripts/check.mjs` from the Semantic repository for its checks.

The optional lineage integration retains its typed HTTP boundary. Semantic uses
`SEMANTIC_LINEAGE_URL`, defaulting to `http://127.0.0.1:7420`, to read an externally
operated source service. Moving the app does not install that service or generate
a new lineage snapshot.

## Local runtime

The app API remains on port 5056. The shared MLflow service remains on port 5055,
using the existing `ra/the-semantic` experiment. No research data or artifacts
are moved or rewritten. The Zendesk export remains an external read-only source.

Local ignored environments, build files, and historical artifacts may remain
under the former app directory. Keep them in place while any process or retained
artifact location references them. They are not application source and should
not be committed. New launches use `../semantic/`.

Update a local `rc` alias to the executable built in
`../semantic/target/debug/researcher-codex`. The Semantic README documents setup
and MCP configuration. Do not restart or reconfigure the shared MLflow service
as part of an app launch.

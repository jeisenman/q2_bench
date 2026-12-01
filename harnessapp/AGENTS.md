# Harness preview

Architecture: `harnessapp` serves embedded `web/` files and a typed, fixed
status response and SERR catalog. `cmd/de-harness` owns loopback binding, HTTP limits, and bounded
shutdown. This is a standalone HTTP preview, not an MCP server.

The command runs a one-pass terminal startup workflow before serving. It
probes configured MCP sessions, then checks the private local SQLite goal
database. Keep provider checks read-only and terminal status free of raw
provider responses. Keep connection errors independent of goal processing.

Dependencies: Go standard library and the embedded Data Engineering catalog. The declarative preview bundle is
`plugins/data-engineering/plugin.json`. It does not load secrets or register
real adapters, background workers, factory execution, or release operations.

The browser modules in `web/` own fixture-only draft, Apply, connection,
editor, and release simulations. `model.mjs` contains state transitions;
`fixtures.mjs` contains nonsecret examples and attributed saved evidence.
`configuration.mjs`, `integration.mjs`, and `harness.mjs` render the tabs.
`app.mjs` owns navigation and the optional browser-timer preview worker.
No browser state is persisted. No editable code is evaluated or executed.

Workflow: edit the preview assets and server together. Keep all simulated
states marked as mock. Use `go test ./harnessapp ./cmd/de-harness` for routing,
status, method, file boundary, and binding checks. Run the repository quality
command before completion. Restart the standalone command after each change
because its assets are embedded at build time. An MCP restart is not needed
unless MCP code or configuration also changes.

Run `node --test harnessapp/model_test.mjs` from the repository root for draft,
failed-Apply, release, conflict, and allowlist state invariants. These are
preview tests, not evidence that real services, release builds, or sandbox
execution are implemented. See `docs/harness-mockup.md` for the preview flow.

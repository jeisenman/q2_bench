# SERR plugin

This plugin exposes the SERR stages, daily routines, and one read-only model
configuration MCP. The `daily-career-routine` entry loads
`src/workspaces/data_engineering/skills/routines/daily-career/SKILL.md` from the
active qtwo_bench checkout. The `daily-prod-support-routine` entry loads
`src/workspaces/data_engineering/skills/routines/prod-support/SKILL.md` from the active qtwo_bench checkout.
These entries add discovery only. Native schedule setup and inbox delivery
remain owned by Codex; installing the plugin does not authorize production
recovery.
`mcp.json` declares the `serr` stdio server through `${PLUGIN_ROOT}/launch-mcp`.
The launcher resolves the current Git checkout and checks its Go module identity
before running `cmd/serr-mcp`. It rejects other projects and needs Bash, Git,
ripgrep, and Go 1.25 or newer. It does not select or change the current chat model.

The MCP uses the Go MCP SDK and the `serrconfig` package. Each lookup reads
`.codex/config.toml`, `.codex/agents/workhorse.toml`, and
`.codex/agents/courier.toml`. It returns only the model and reasoning effort for
direction, workhorse, and courier. Missing or invalid role settings fail closed.
The launcher does not read credentials, call providers, or load production MCPs.

After changes, reinstall with `codex plugin add serr@qtwo-bench` and start a fresh
MCP process. Do not copy plugin caches manually. Run `go test ./serrconfig
./cmd/serr-mcp`. Set `SERR_INSTALLED_PLUGIN_ROOT` to the local installed plugin
path to include the fresh-process transport test. Run the repository quality
command before declaring the change complete. Do not modify `start-codex` or
the daily-chat behavior when changing the model lookup.

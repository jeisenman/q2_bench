# Three-tab localhost scaffold

This is the working interface preview for the
[application spec](harness-application-spec.md). It does not invoke the factory.

## Run

From the repository root:

```bash
go run ./cmd/de-harness
```

Open <http://127.0.0.1:4174/>. Use `--addr 127.0.0.1:<port>` to select another
loopback port. Stop the owned process with Ctrl+C. Assets are embedded: stop
and relaunch the command after changing Go or frontend files.

The original connection-only mock remains separate on port 4173 when running.
Port 4174 serves the new three-tab application scaffold.

## Configuration

- Filter settings by service or environment and search variable names.
- Reveal sample password values and type replacements.
- Review a diff, with secret values omitted, then Apply sample changes.
- The endpoint-failure scenario keeps the newly saved in-memory values and
  shows the failure in Integration. Discard drafts leaves saved values alone.

No `.env` file is opened. Every credential is an explicit sample value.
Use sample input only. Reloading the page or Reset preview discards all edits.

## Integration

- Search, filter, and inspect source evidence for each connection.
- Initial rows are attributed saved results, not fresh connectivity claims.
- Refresh mock checks or an individual row to create simulated results with
  last-refreshed times. Such results are labeled Mock passed / Mock failed.
- Start the optional preview worker for a browser-only refresh every 30 seconds.
  This demo interval is separate from the unapproved production worker defaults.

No refresh sends traffic to a provider. The real background process, CLI status
persistence, and service authentication are not implemented in this scaffold.

## Harness

- Tools appear before skills and the editable PR-filing agent example.
- Edit descriptions, Go real/mock examples, JSON schemas, skill instructions,
  and declared connector-tool allowlists. Closed editors retain drafts.
- Review a diff before Apply. Choose a passing release, failed mock contracts,
  or installation conflict to inspect the different outcomes.
- Failed checks keep the prior installed version and draft. Conflict denial
  keeps the local edit and previous version. Acceptance installs the sample
  candidate; pending conflicts block another Apply to the same preview target.
- Preview a mock tool response or inspect a standalone skill without starting
  an agent. No implementation example is evaluated or compiled.

Builds, mock contracts, releases, distribution, and MCP recreation shown in
the UI are simulations. They do not modify the declarative plugin fixture or
repository files. The factory, real sandbox executor, deployments, worktree
creation, GitHub pushes, and PR filing are not connected.

## Structure and checks

- `cmd/de-harness`: loopback-only Go server command.
- `harnessapp`: embedded assets, typed read-only status route, and HTTP tests.
- `harnessapp/web`: buildless frontend modules, sample data, and state model.
- `plugins/data-engineering/plugin.json`: declarative preview bundle fixture.

```bash
go test ./harnessapp ./cmd/de-harness
node --test harnessapp/model_test.mjs
uv run python scripts/check.py
```

`GET /api/status` declares mock mode, with real secrets, real execution, and
factory execution disabled. Other API routes are absent and mutation requests
are rejected. Source files, directory listings, and `.env` are not served.
Browser layout and click verification require the browser plugin; report that
limit if it is unavailable. State tests do not replace rendered browser QA.

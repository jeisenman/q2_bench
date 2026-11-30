# US-to-Canada connection regression

## Purpose

Verify Canada AKS and ADLS reads when the normal Kubernetes context is US.
This opt-in integration test makes no production writes.

## Architecture and dependencies

`connection_test.go` uses the installed Azure CLI, kubectl, and kubelogin.
It requires an authenticated production Azure session and the `l3-us01`
context. Each child receives a private temporary `KUBECONFIG`. Explicit
file and context arguments protect the normal configuration as well.

Azure CLI 2.90.0 invokes kubelogin after fetching AKS credentials without
forwarding `--file`. Setting the child environment prevents that conversion
from rewriting the normal kubeconfig. Explicit Azure CLI authentication
prevents fresh credentials from waiting for device-code sign-in.

## Workflow

1. Capture the normal kubeconfig and verify US is selected.
2. Export only US into a private temporary kubeconfig.
3. Acquire a production Azure token and fetch Canada user credentials.
4. Convert only the temporary Canada context to Azure CLI authentication.
5. Verify Canada context, authentication mode, and API endpoint identity.
6. Read Canada's scheduler namespace and one page of storage containers.
7. Verify normal kubeconfig content and permissions remain unchanged,
   including when a command fails. Remove temporary credentials.

## Verification

From the repository root:

```bash
Q2_LIVE_US_CA=1 go test -count=1 -v ./src/workspaces/data_engineering/investigations/us_ca_connections_2026_11_24
```

Without the opt-in variable, the live test skips. Commands have deadlines;
errors report categories without credential or resource payloads. No automatic
login, retry, or global context switch occurs. Expired-login recovery is not
covered. Do not run this test while another process edits the normal kubeconfig.

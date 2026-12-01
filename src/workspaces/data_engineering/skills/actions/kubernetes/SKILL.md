---
name: k8s
description: Prepare and verify Kubernetes access for approved AKS clusters. Use for Azure CLI sign-in, US-01 or CA-02 credentials, kubeconfig checks, and bounded Kubernetes API verification.
---

# Kubernetes access

Confirm the region and scope before preparing access. For the active
`daily-prod-support-routine`, use the accepted scope to prepare the required
regional contexts and perform the routine's read-only health checks. For
other tasks, confirm authorization for the target and action. Use the calling
workflow's authorization for any workload operation.

## Prepare the regional context

1. Confirm the Azure tenant, subscription, resource group, cluster, and
   context from approved configuration. Verify each region independently.
2. If the Azure CLI session is missing, follow the
   [Azure CLI login procedure](references/azure-cli-login.md). The user
   completes interactive sign-in and MFA.
3. Use a login Bash shell that loads `~/.bash_profile`. Check that the
   helper for the approved region exists before calling it.

   | Region | Check helper | Load credentials |
   | --- | --- | --- |
   | US-01 | `declare -F uscreds` | `uscreds` |
   | CA-02 | `declare -F cacreds` | `cacreds` |

The helpers call `az aks get-credentials` with explicit regional arguments
and merge user credentials into local kubeconfig. They do not sign in to
Azure, change the active subscription, use `--admin`, or perform a workload
operation. If the required helper is missing, report the affected region and
continue independent checks in scope. Kubeconfig persists across shells.
Kubernetes uses `~/.kube/config` when `KUBECONFIG` is unset.

## Verify access

Check that the expected context is present and verify the current selection.
Use the context from the approved regional configuration.

```bash
kubectl config get-contexts --output=name
kubectl config current-context
```

These commands read local state. When the task requires API access evidence,
use one authorized read against the exact regional context.

```bash
kubectl --context <verified-context> get --raw=/version --request-timeout=10s
```

Report local context and API access separately. Record only whether the API
check succeeded. Treat API reachability and namespace or workload access as
separate results. Pass an explicit context on each cluster command and an
explicit namespace for namespaced workload commands. Report an access failure
once and continue independent checks in scope.

Keep kubeconfig contents, certificates, tokens, and raw credential output
out of logs and reports.

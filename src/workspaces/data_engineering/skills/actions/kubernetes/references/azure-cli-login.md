# Azure CLI login

Use this skill when a task needs Azure CLI authentication. Confirm the tenant
from the task or approved configuration. Do not guess a tenant or use a tenant
from another region.

When this action supports the active `daily-prod-support-routine`, its accepted
scope authorizes the routine's required read-only access checks in US-01 and
CA-02. Do not request another approval for those checks. This credential action
grants no additional recovery permissions. If interactive sign-in is needed,
stop for the user to complete it; do not treat routine scope as consent to
handle credentials.

## Sign in

In the user's interactive shell, check that the CLI is installed and sign in
to the verified tenant:

```bash
az version
az login --tenant <verified-tenant-id>
```

The user completes browser sign-in and MFA. If normal browser sign-in is
unavailable, use `az login --tenant <verified-tenant-id> --use-device-code`
and let the user complete the displayed flow. Do not request, copy, or store a
password, token, or device code in chat, a file, or command output.

Azure CLI stores the user session in its local credential cache. There is no
need to export a token or run a command in a subshell. Do not change the active
subscription with `az account set` unless the task requires it and the user
approved that scope. Prefer commands that pass the required subscription
explicitly.

## Verify

First inspect only the active non-secret context:

```bash
az account show --query '{tenant:tenantId,subscription:id,name:name}' --output table
```

This reads the cached CLI context. It does not prove that the session can
obtain an access token or access a resource. For the daily production support
routine, use its accepted scope for its read-only regional checks. For other
tasks, confirm the target and authorization before acquiring a token. This
credential action grants no additional recovery permissions. Print only its
expiry time:

```bash
az account get-access-token --resource https://management.azure.com/ --query expiresOn --output tsv
```

This confirms token acquisition for Azure Resource Manager. It does not prove
permission to a particular resource, Azure DevOps, Kubernetes, or Databricks.
Use one separately authorized, bounded read against the exact target to verify
that access. Do not retry automatically.

## Boundaries

- Use an interactive user session. Do not create a service principal or
  retrieve, print, or persist a token as part of login setup.
- Do not guess tenant, subscription, resource, or environment values.
- Do not change the active subscription or make provider changes as a
  connectivity check.
- Report cached context, successful token acquisition, and provider access as
  separate results.

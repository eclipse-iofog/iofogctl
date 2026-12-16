---
title: "iofogctl delete serviceaccount"
description: "Delete a ServiceAccount. Usage, flags and examples of the iofogctl delete serviceaccount command."
audience: operator
---

# iofogctl delete serviceaccount

Delete a ServiceAccount

## Synopsis

Delete a ServiceAccount from the Controller. ServiceAccounts are application-scoped; use APPLICATION_NAME/SERVICE_ACCOUNT_NAME (e.g. myapp/my-sa).

```text
iofogctl delete serviceaccount APPLICATION_NAME/SERVICE_ACCOUNT_NAME [flags]
```

## Examples

```bash
iofogctl delete serviceaccount myapp/my-sa
```

## Options

```text
  -h, --help   help for serviceaccount
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
      --delete-namespace   Also delete the Kubernetes namespace (never deletes "default")
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl delete](iofogctl_delete.md): Delete an existing resource

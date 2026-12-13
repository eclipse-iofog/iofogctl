---
title: "iofogctl describe serviceaccount"
description: "Get detailed information about a ServiceAccount. Usage, flags and examples of the iofogctl describe serviceaccount command."
audience: operator
---

# iofogctl describe serviceaccount

Get detailed information about a ServiceAccount

## Synopsis

Get detailed information about a ServiceAccount. ServiceAccounts are application-scoped; use APPLICATION_NAME/SERVICE_ACCOUNT_NAME (e.g. myapp/my-sa).

```text
iofogctl describe serviceaccount APPLICATION_NAME/SERVICE_ACCOUNT_NAME [flags]
```

## Examples

```bash
iofogctl describe serviceaccount myapp/my-sa
```

## Options

```text
  -h, --help                 help for serviceaccount
  -o, --output-file string   YAML output file
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl describe](iofogctl_describe.md): Get detailed information about an existing resource

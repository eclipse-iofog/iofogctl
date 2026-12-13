---
title: "iofogctl delete application"
description: "Delete an application. Usage, flags and examples of the iofogctl delete application command."
audience: operator
---

# iofogctl delete application

Delete an application

## Synopsis

Delete an application and all its components

```text
iofogctl delete application NAME [flags]
```

## Examples

```bash
iofogctl delete application NAME
```

## Options

```text
  -h, --help   help for application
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

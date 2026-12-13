---
title: "iofogctl delete controller"
description: "Delete a Controller. Usage, flags and examples of the iofogctl delete controller command."
audience: operator
---

# iofogctl delete controller

Delete a Controller

## Synopsis

Delete a Controller.

```text
iofogctl delete controller NAME [flags]
```

## Examples

```bash
iofogctl delete controller NAME
```

## Options

```text
  -h, --help   help for controller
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

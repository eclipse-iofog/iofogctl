---
title: "potctl delete controller"
description: "Delete a Controller. Usage, flags and examples of the potctl delete controller command."
audience: operator
---

# potctl delete controller

Delete a Controller

## Synopsis

Delete a Controller.

```text
potctl delete controller NAME [flags]
```

## Examples

```bash
potctl delete controller NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

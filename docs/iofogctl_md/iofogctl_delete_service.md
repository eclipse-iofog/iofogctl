---
title: "iofogctl delete service"
description: "Delete a Service. Usage, flags and examples of the iofogctl delete service command."
audience: operator
---

# iofogctl delete service

Delete a Service

## Synopsis

Delete a Service from the Controller.

```text
iofogctl delete service NAME [flags]
```

## Examples

```bash
iofogctl delete service NAME
```

## Options

```text
  -h, --help   help for service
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

---
title: "potctl delete service"
description: "Delete a Service. Usage, flags and examples of the potctl delete service command."
audience: operator
---

# potctl delete service

Delete a Service

## Synopsis

Delete a Service from the Controller.

```text
potctl delete service NAME [flags]
```

## Examples

```bash
potctl delete service NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

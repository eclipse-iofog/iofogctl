---
title: "potctl delete runtimeclass"
description: "Delete a RuntimeClass. Usage, flags and examples of the potctl delete runtimeclass command."
audience: operator
---

# potctl delete runtimeclass

Delete a RuntimeClass

## Synopsis

Delete a RuntimeClass from the Controller.

```text
potctl delete runtimeclass NAME [flags]
```

## Examples

```bash
potctl delete runtimeclass NAME
```

## Options

```text
  -h, --help   help for runtimeclass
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

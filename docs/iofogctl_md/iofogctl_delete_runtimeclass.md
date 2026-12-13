---
title: "iofogctl delete runtimeclass"
description: "Delete a RuntimeClass. Usage, flags and examples of the iofogctl delete runtimeclass command."
audience: operator
---

# iofogctl delete runtimeclass

Delete a RuntimeClass

## Synopsis

Delete a RuntimeClass from the Controller.

```text
iofogctl delete runtimeclass NAME [flags]
```

## Examples

```bash
iofogctl delete runtimeclass NAME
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
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl delete](iofogctl_delete.md): Delete an existing resource

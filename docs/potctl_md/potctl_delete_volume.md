---
title: "potctl delete volume"
description: "Delete a Volume. Usage, flags and examples of the potctl delete volume command."
audience: operator
---

# potctl delete volume

Delete a Volume

## Synopsis

Delete a Volume.

The Volume will be deleted from the Agents that it is stored on.

```text
potctl delete volume NAME [flags]
```

## Examples

```bash
potctl delete volume NAME
```

## Options

```text
  -h, --help   help for volume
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

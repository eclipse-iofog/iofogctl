---
title: "iofogctl delete volume-mount"
description: "Delete a Volume Mount. Usage, flags and examples of the iofogctl delete volume-mount command."
audience: operator
---

# iofogctl delete volume-mount

Delete a Volume Mount

## Synopsis

Delete a Volume Mount from the Controller.

```text
iofogctl delete volume-mount NAME [flags]
```

## Examples

```bash
iofogctl delete volume-mount NAME
```

## Options

```text
  -h, --help   help for volume-mount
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

---
title: "iofogctl delete knowledge"
description: "Delete Knowledge. Usage, flags and examples of the iofogctl delete knowledge command."
audience: operator
---

# iofogctl delete knowledge

Delete Knowledge

## Synopsis

Delete Knowledge from the Controller.

```text
iofogctl delete knowledge NAME [flags]
```

## Examples

```bash
iofogctl delete knowledge NAME
```

## Options

```text
  -h, --help   help for knowledge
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

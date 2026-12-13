---
title: "potctl delete knowledge"
description: "Delete Knowledge. Usage, flags and examples of the potctl delete knowledge command."
audience: operator
---

# potctl delete knowledge

Delete Knowledge

## Synopsis

Delete Knowledge from the Controller.

```text
potctl delete knowledge NAME [flags]
```

## Examples

```bash
potctl delete knowledge NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

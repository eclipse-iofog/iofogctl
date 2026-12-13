---
title: "iofogctl delete model"
description: "Delete a Model. Usage, flags and examples of the iofogctl delete model command."
audience: operator
---

# iofogctl delete model

Delete a Model

## Synopsis

Delete a Model from the Controller.

```text
iofogctl delete model NAME [flags]
```

## Examples

```bash
iofogctl delete model NAME
```

## Options

```text
  -h, --help   help for model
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

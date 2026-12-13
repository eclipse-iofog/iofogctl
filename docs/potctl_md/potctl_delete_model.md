---
title: "potctl delete model"
description: "Delete a Model. Usage, flags and examples of the potctl delete model command."
audience: operator
---

# potctl delete model

Delete a Model

## Synopsis

Delete a Model from the Controller.

```text
potctl delete model NAME [flags]
```

## Examples

```bash
potctl delete model NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

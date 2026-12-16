---
title: "potctl delete configmap"
description: "Delete a ConfigMap. Usage, flags and examples of the potctl delete configmap command."
audience: operator
---

# potctl delete configmap

Delete a ConfigMap

## Synopsis

Delete a ConfigMap from the Controller.

```text
potctl delete configmap NAME [flags]
```

## Examples

```bash
potctl delete configmap NAME
```

## Options

```text
  -h, --help   help for configmap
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

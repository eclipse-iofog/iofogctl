---
title: "iofogctl delete configmap"
description: "Delete a ConfigMap. Usage, flags and examples of the iofogctl delete configmap command."
audience: operator
---

# iofogctl delete configmap

Delete a ConfigMap

## Synopsis

Delete a ConfigMap from the Controller.

```text
iofogctl delete configmap NAME [flags]
```

## Examples

```bash
iofogctl delete configmap NAME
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
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl delete](iofogctl_delete.md): Delete an existing resource

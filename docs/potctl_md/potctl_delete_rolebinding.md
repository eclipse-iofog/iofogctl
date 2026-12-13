---
title: "potctl delete rolebinding"
description: "Delete a RoleBinding. Usage, flags and examples of the potctl delete rolebinding command."
audience: operator
---

# potctl delete rolebinding

Delete a RoleBinding

## Synopsis

Delete a RoleBinding from the Controller.

```text
potctl delete rolebinding NAME [flags]
```

## Examples

```bash
potctl delete rolebinding NAME
```

## Options

```text
  -h, --help   help for rolebinding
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

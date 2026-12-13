---
title: "potctl delete role"
description: "Delete a Role. Usage, flags and examples of the potctl delete role command."
audience: operator
---

# potctl delete role

Delete a Role

## Synopsis

Delete a Role from the Controller.

```text
potctl delete role NAME [flags]
```

## Examples

```bash
potctl delete role NAME
```

## Options

```text
  -h, --help   help for role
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

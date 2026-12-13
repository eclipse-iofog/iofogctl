---
title: "iofogctl delete role"
description: "Delete a Role. Usage, flags and examples of the iofogctl delete role command."
audience: operator
---

# iofogctl delete role

Delete a Role

## Synopsis

Delete a Role from the Controller.

```text
iofogctl delete role NAME [flags]
```

## Examples

```bash
iofogctl delete role NAME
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
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl delete](iofogctl_delete.md): Delete an existing resource

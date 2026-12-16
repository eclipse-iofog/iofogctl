---
title: "iofogctl delete registry"
description: "Delete a Registry. Usage, flags and examples of the iofogctl delete registry command."
audience: operator
---

# iofogctl delete registry

Delete a Registry

## Synopsis

Delete a Registry from the Controller.

```text
iofogctl delete registry ID [flags]
```

## Examples

```bash
iofogctl delete registry ID
```

## Options

```text
  -h, --help   help for registry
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

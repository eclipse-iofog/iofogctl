---
title: "potctl delete registry"
description: "Delete a Registry. Usage, flags and examples of the potctl delete registry command."
audience: operator
---

# potctl delete registry

Delete a Registry

## Synopsis

Delete a Registry from the Controller.

```text
potctl delete registry ID [flags]
```

## Examples

```bash
potctl delete registry ID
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

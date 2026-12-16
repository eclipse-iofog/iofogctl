---
title: "iofogctl delete secret"
description: "Delete a Secret. Usage, flags and examples of the iofogctl delete secret command."
audience: operator
---

# iofogctl delete secret

Delete a Secret

## Synopsis

Delete a Secret from the Controller.

```text
iofogctl delete secret NAME [flags]
```

## Examples

```bash
iofogctl delete secret NAME
```

## Options

```text
  -h, --help   help for secret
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

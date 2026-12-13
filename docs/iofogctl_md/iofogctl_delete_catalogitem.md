---
title: "iofogctl delete catalogitem"
description: "Delete a Catalog item. Usage, flags and examples of the iofogctl delete catalogitem command."
audience: operator
---

# iofogctl delete catalogitem

Delete a Catalog item

## Synopsis

Delete a Catalog item from the Controller.

```text
iofogctl delete catalogitem NAME [flags]
```

## Examples

```bash
iofogctl delete catalogitem NAME
```

## Options

```text
  -h, --help   help for catalogitem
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

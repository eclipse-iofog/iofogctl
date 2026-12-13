---
title: "potctl delete catalogitem"
description: "Delete a Catalog item. Usage, flags and examples of the potctl delete catalogitem command."
audience: operator
---

# potctl delete catalogitem

Delete a Catalog item

## Synopsis

Delete a Catalog item from the Controller.

```text
potctl delete catalogitem NAME [flags]
```

## Examples

```bash
potctl delete catalogitem NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

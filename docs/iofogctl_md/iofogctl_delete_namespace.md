---
title: "iofogctl delete namespace"
description: "Delete a Namespace. Usage, flags and examples of the iofogctl delete namespace command."
audience: operator
---

# iofogctl delete namespace

Delete a Namespace

## Synopsis

Delete a Namespace.

The Namespace must be empty.

If you would like to delete all resources in the Namespace, use the --force flag.

```text
iofogctl delete namespace NAME [flags]
```

## Examples

```bash
iofogctl delete namespace NAME
```

## Options

```text
      --force   Force deletion of all resources within the Namespace
  -h, --help    help for namespace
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

---
title: "iofogctl delete all"
description: "Delete all resources within a namespace. Usage, flags and examples of the iofogctl delete all command."
audience: operator
---

# iofogctl delete all

Delete all resources within a namespace

## Synopsis

Delete all resources within a namespace.

Tears down every component of the cluster in that namespace: the control plane, its edge nodes and their workloads.

If you don't want to tear down the deployments but would like to free up the Namespace, use the disconnect command instead.

```text
iofogctl delete all [flags]
```

## Examples

```bash
iofogctl delete all -n NAMESPACE
```

## Options

```text
      --detached   Specify command is to run against detached resources
      --force      Force deletion of Agents
  -h, --help       help for all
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

---
title: "iofogctl create namespace"
description: "Create a Namespace. Usage, flags and examples of the iofogctl create namespace command."
audience: operator
---

# iofogctl create namespace

Create a Namespace

## Synopsis

Create a Namespace.

A Namespace holds one cluster: one control plane and the edge nodes connected to it.

One iofogctl installation can manage any number of clusters, one per Namespace.

```text
iofogctl create namespace NAME [flags]
```

## Examples

```bash
iofogctl create namespace NAME
```

## Options

```text
  -h, --help   help for namespace
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl create](iofogctl_create.md): Create a resource

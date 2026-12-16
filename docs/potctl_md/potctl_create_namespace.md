---
title: "potctl create namespace"
description: "Create a Namespace. Usage, flags and examples of the potctl create namespace command."
audience: operator
---

# potctl create namespace

Create a Namespace

## Synopsis

Create a Namespace.

A Namespace holds one cluster: one control plane and the edge nodes connected to it.

One potctl installation can manage any number of clusters, one per Namespace.

```text
potctl create namespace NAME [flags]
```

## Examples

```bash
potctl create namespace NAME
```

## Options

```text
  -h, --help   help for namespace
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl create](potctl_create.md): Create a resource

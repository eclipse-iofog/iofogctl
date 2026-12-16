---
title: "iofogctl attach agent"
description: "Attach an Agent to an existing Namespace. Usage, flags and examples of the iofogctl attach agent command."
audience: operator
---

# iofogctl attach agent

Attach an Agent to an existing Namespace

## Synopsis

Attach a detached Agent to an existing Namespace.

The Agent will be provisioned with the Controller within the Namespace.

```text
iofogctl attach agent NAME [flags]
```

## Examples

```bash
iofogctl attach agent NAME
```

## Options

```text
  -h, --help   help for agent
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl attach](iofogctl_attach.md): Attach one resource to another

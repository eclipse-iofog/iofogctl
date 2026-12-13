---
title: "potctl attach agent"
description: "Attach an Agent to an existing Namespace. Usage, flags and examples of the potctl attach agent command."
audience: operator
---

# potctl attach agent

Attach an Agent to an existing Namespace

## Synopsis

Attach a detached Agent to an existing Namespace.

The Agent will be provisioned with the Controller within the Namespace.

```text
potctl attach agent NAME [flags]
```

## Examples

```bash
potctl attach agent NAME
```

## Options

```text
  -h, --help   help for agent
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl attach](potctl_attach.md): Attach one resource to another

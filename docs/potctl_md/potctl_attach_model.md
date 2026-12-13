---
title: "potctl attach model"
description: "Attach a Model to existing Agents. Usage, flags and examples of the potctl attach model command."
audience: operator
---

# potctl attach model

Attach a Model to existing Agents

## Synopsis

Attach a Model to existing Agents.

```text
potctl attach model NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
potctl attach model NAME AGENT_NAME1 AGENT_NAME2
```

## Options

```text
  -h, --help   help for model
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl attach](potctl_attach.md): Attach one resource to another

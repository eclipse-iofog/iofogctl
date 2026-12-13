---
title: "potctl detach model"
description: "Detach a Model from existing Agents. Usage, flags and examples of the potctl detach model command."
audience: operator
---

# potctl detach model

Detach a Model from existing Agents

## Synopsis

Detach a Model from existing Agents.

```text
potctl detach model NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
potctl detach model NAME AGENT_NAME1 AGENT_NAME2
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

* [potctl detach](potctl_detach.md): Detach one resource from another

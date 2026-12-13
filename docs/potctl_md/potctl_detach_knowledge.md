---
title: "potctl detach knowledge"
description: "Detach Knowledge from existing Agents. Usage, flags and examples of the potctl detach knowledge command."
audience: operator
---

# potctl detach knowledge

Detach Knowledge from existing Agents

## Synopsis

Detach Knowledge from existing Agents.

```text
potctl detach knowledge NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
potctl detach knowledge NAME AGENT_NAME1 AGENT_NAME2
```

## Options

```text
  -h, --help   help for knowledge
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl detach](potctl_detach.md): Detach one resource from another

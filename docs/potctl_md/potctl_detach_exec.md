---
title: "potctl detach exec"
description: "Remove fog debug exec from an Agent. Usage, flags and examples of the potctl detach exec command."
audience: operator
---

# potctl detach exec

Remove fog debug exec from an Agent

## Synopsis

Remove fog debug exec resources provisioned with attach exec agent.

## Examples

```bash
potctl detach exec agent AgentName
```

## Options

```text
  -h, --help   help for exec
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl detach](potctl_detach.md): Detach one resource from another
* [potctl detach exec agent](potctl_detach_exec_agent.md): Remove fog debug exec from an Agent

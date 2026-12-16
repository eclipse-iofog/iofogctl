---
title: "potctl detach exec agent"
description: "Remove fog debug exec from an Agent. Usage, flags and examples of the potctl detach exec agent command."
audience: operator
---

# potctl detach exec agent

Remove fog debug exec from an Agent

## Synopsis

Remove the debug microservice provisioned for Agent exec via DELETE /iofog/{uuid}/exec.

```text
potctl detach exec agent NAME [flags]
```

## Examples

```bash
potctl detach exec agent AgentName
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

* [potctl detach exec](potctl_detach_exec.md): Remove fog debug exec from an Agent

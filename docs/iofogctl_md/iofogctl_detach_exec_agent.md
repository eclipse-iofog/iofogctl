---
title: "iofogctl detach exec agent"
description: "Remove fog debug exec from an Agent. Usage, flags and examples of the iofogctl detach exec agent command."
audience: operator
---

# iofogctl detach exec agent

Remove fog debug exec from an Agent

## Synopsis

Remove the debug microservice provisioned for Agent exec via DELETE /iofog/{uuid}/exec.

```text
iofogctl detach exec agent NAME [flags]
```

## Examples

```bash
iofogctl detach exec agent AgentName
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

* [iofogctl detach exec](iofogctl_detach_exec.md): Remove fog debug exec from an Agent

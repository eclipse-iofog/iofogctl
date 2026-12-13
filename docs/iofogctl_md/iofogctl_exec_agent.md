---
title: "iofogctl exec agent"
description: "Open an interactive exec session on an Agent debug shell. Usage, flags and examples of the iofogctl exec agent command."
audience: operator
---

# iofogctl exec agent

Open an interactive exec session on an Agent debug shell

## Synopsis

Open a WebSocket exec session to the Agent debug microservice. Provisions fog debug exec automatically when it is not already enabled.

```text
iofogctl exec agent AgentName [DEBUG_IMAGE] [flags]
```

## Examples

```bash
iofogctl exec agent AgentName
iofogctl exec agent AgentName ghcr.io/org/debug:latest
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

* [iofogctl exec](iofogctl_exec.md): Open an exec session on a resource

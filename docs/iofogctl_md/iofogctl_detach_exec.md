---
title: "iofogctl detach exec"
description: "Remove fog debug exec from an Agent. Usage, flags and examples of the iofogctl detach exec command."
audience: operator
---

# iofogctl detach exec

Remove fog debug exec from an Agent

## Synopsis

Remove fog debug exec resources provisioned with attach exec agent.

## Examples

```bash
iofogctl detach exec agent AgentName
```

## Options

```text
  -h, --help   help for exec
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl detach](iofogctl_detach.md): Detach one resource from another
* [iofogctl detach exec agent](iofogctl_detach_exec_agent.md): Remove fog debug exec from an Agent

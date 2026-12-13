---
title: "iofogctl detach"
description: "Detach one resource from another. Usage, flags and examples of the iofogctl detach command."
audience: operator
---

# iofogctl detach

Detach one resource from another

## Synopsis

Detach one resource from another.

## Examples

```bash
iofogctl detach
```

## Options

```text
  -h, --help   help for detach
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads
* [iofogctl detach agent](iofogctl_detach_agent.md): Detach an Agent
* [iofogctl detach exec](iofogctl_detach_exec.md): Remove fog debug exec from an Agent
* [iofogctl detach knowledge](iofogctl_detach_knowledge.md): Detach Knowledge from existing Agents
* [iofogctl detach model](iofogctl_detach_model.md): Detach a Model from existing Agents
* [iofogctl detach runtimeclass](iofogctl_detach_runtimeclass.md): Detach a RuntimeClass from existing Agents
* [iofogctl detach volume-mount](iofogctl_detach_volume-mount.md): Detach a Volume Mount from existing Agents

---
title: "potctl detach"
description: "Detach one resource from another. Usage, flags and examples of the potctl detach command."
audience: operator
---

# potctl detach

Detach one resource from another

## Synopsis

Detach one resource from another.

## Examples

```bash
potctl detach
```

## Options

```text
  -h, --help   help for detach
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads
* [potctl detach agent](potctl_detach_agent.md): Detach an Agent
* [potctl detach exec](potctl_detach_exec.md): Remove fog debug exec from an Agent
* [potctl detach knowledge](potctl_detach_knowledge.md): Detach Knowledge from existing Agents
* [potctl detach model](potctl_detach_model.md): Detach a Model from existing Agents
* [potctl detach runtimeclass](potctl_detach_runtimeclass.md): Detach a RuntimeClass from existing Agents
* [potctl detach volume-mount](potctl_detach_volume-mount.md): Detach a Volume Mount from existing Agents

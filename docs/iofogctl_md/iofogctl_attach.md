---
title: "iofogctl attach"
description: "Attach one resource to another. Usage, flags and examples of the iofogctl attach command."
audience: operator
---

# iofogctl attach

Attach one resource to another

## Synopsis

Attach one resource to another.

## Examples

```bash
iofogctl attach
```

## Options

```text
  -h, --help   help for attach
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads
* [iofogctl attach agent](iofogctl_attach_agent.md): Attach an Agent to an existing Namespace
* [iofogctl attach exec](iofogctl_attach_exec.md): Provision fog debug exec on an Agent
* [iofogctl attach knowledge](iofogctl_attach_knowledge.md): Attach Knowledge to existing Agents
* [iofogctl attach model](iofogctl_attach_model.md): Attach a Model to existing Agents
* [iofogctl attach runtimeclass](iofogctl_attach_runtimeclass.md): Attach a RuntimeClass to existing Agents
* [iofogctl attach volume-mount](iofogctl_attach_volume-mount.md): Attach a Volume Mount to existing Agents

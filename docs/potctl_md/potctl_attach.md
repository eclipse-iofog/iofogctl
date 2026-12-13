---
title: "potctl attach"
description: "Attach one resource to another. Usage, flags and examples of the potctl attach command."
audience: operator
---

# potctl attach

Attach one resource to another

## Synopsis

Attach one resource to another.

## Examples

```bash
potctl attach
```

## Options

```text
  -h, --help   help for attach
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads
* [potctl attach agent](potctl_attach_agent.md): Attach an Agent to an existing Namespace
* [potctl attach exec](potctl_attach_exec.md): Provision fog debug exec on an Agent
* [potctl attach knowledge](potctl_attach_knowledge.md): Attach Knowledge to existing Agents
* [potctl attach model](potctl_attach_model.md): Attach a Model to existing Agents
* [potctl attach runtimeclass](potctl_attach_runtimeclass.md): Attach a RuntimeClass to existing Agents
* [potctl attach volume-mount](potctl_attach_volume-mount.md): Attach a Volume Mount to existing Agents

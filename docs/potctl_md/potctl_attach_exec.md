---
title: "potctl attach exec"
description: "Provision fog debug exec on an Agent. Usage, flags and examples of the potctl attach exec command."
audience: operator
---

# potctl attach exec

Provision fog debug exec on an Agent

## Synopsis

Provision fog debug exec resources. Use exec agent to open an interactive shell after provisioning.

## Examples

```bash
potctl attach exec agent AgentName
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

* [potctl attach](potctl_attach.md): Attach one resource to another
* [potctl attach exec agent](potctl_attach_exec_agent.md): Provision a fog debug exec microservice on an Agent

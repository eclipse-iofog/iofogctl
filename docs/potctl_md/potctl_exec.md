---
title: "potctl exec"
description: "Open an exec session on a resource. Usage, flags and examples of the potctl exec command."
audience: operator
---

# potctl exec

Open an exec session on a resource

## Synopsis

Open an exec session on a Microservice or an Agent.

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

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads
* [potctl exec agent](potctl_exec_agent.md): Open an interactive exec session on an Agent debug shell
* [potctl exec microservice](potctl_exec_microservice.md): Open an interactive exec session to a Microservice

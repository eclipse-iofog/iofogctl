---
title: "potctl exec microservice"
description: "Open an interactive exec session to a Microservice. Usage, flags and examples of the potctl exec microservice command."
audience: operator
---

# potctl exec microservice

Open an interactive exec session to a Microservice

## Synopsis

Open a WebSocket exec session to a running Microservice. No attach step is required.

```text
potctl exec microservice AppName/MsvcName [flags]
```

## Examples

```bash
potctl exec microservice AppName/MicroserviceName
```

## Options

```text
  -h, --help   help for microservice
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl exec](potctl_exec.md): Open an exec session on a resource

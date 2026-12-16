---
title: "iofogctl exec microservice"
description: "Open an interactive exec session to a Microservice. Usage, flags and examples of the iofogctl exec microservice command."
audience: operator
---

# iofogctl exec microservice

Open an interactive exec session to a Microservice

## Synopsis

Open a WebSocket exec session to a running Microservice. No attach step is required.

```text
iofogctl exec microservice AppName/MsvcName [flags]
```

## Examples

```bash
iofogctl exec microservice AppName/MicroserviceName
```

## Options

```text
  -h, --help   help for microservice
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl exec](iofogctl_exec.md): Open an exec session on a resource

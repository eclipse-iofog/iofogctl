---
title: "iofogctl stop microservice"
description: "Stop a microservice. Usage, flags and examples of the iofogctl stop microservice command."
audience: operator
---

# iofogctl stop microservice

Stop a microservice

## Synopsis

Stop a microservice.

```text
iofogctl stop microservice AppNAME/MsvcNAME [flags]
```

## Examples

```bash
iofogctl stop microservice AppNAME/MsvcNAME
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

* [iofogctl stop](iofogctl_stop.md): Stop a resource

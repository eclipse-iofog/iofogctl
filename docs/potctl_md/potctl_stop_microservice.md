---
title: "potctl stop microservice"
description: "Stop a microservice. Usage, flags and examples of the potctl stop microservice command."
audience: operator
---

# potctl stop microservice

Stop a microservice

## Synopsis

Stop a microservice.

```text
potctl stop microservice AppNAME/MsvcNAME [flags]
```

## Examples

```bash
potctl stop microservice AppNAME/MsvcNAME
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

* [potctl stop](potctl_stop.md): Stop a resource

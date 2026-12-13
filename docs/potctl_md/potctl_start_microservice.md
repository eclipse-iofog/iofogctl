---
title: "potctl start microservice"
description: "Start a microservice. Usage, flags and examples of the potctl start microservice command."
audience: operator
---

# potctl start microservice

Start a microservice

## Synopsis

Start a microservice.

```text
potctl start microservice AppNAME/MsvcNAME [flags]
```

## Examples

```bash
potctl start microservice AppNAME/MsvcNAME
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

* [potctl start](potctl_start.md): Start a resource

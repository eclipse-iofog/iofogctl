---
title: "potctl move microservice"
description: "Move a Microservice to another Agent in the same Namespace. Usage, flags and examples of the potctl move microservice command."
audience: operator
---

# potctl move microservice

Move a Microservice to another Agent in the same Namespace

## Synopsis

Move a Microservice to another Agent in the same Namespace

```text
potctl move microservice NAME AGENT_NAME [flags]
```

## Examples

```bash
potctl move microservice NAME AGENT_NAME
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

* [potctl move](potctl_move.md): Move an existing resource within the current Namespace

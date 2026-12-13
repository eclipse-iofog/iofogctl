---
title: "potctl move"
description: "Move an existing resource within the current Namespace. Usage, flags and examples of the potctl move command."
audience: operator
---

# potctl move

Move an existing resource within the current Namespace

## Synopsis

Move an existing resource within the current Namespace.

## Options

```text
  -h, --help   help for move
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads
* [potctl move agent](potctl_move_agent.md): Move an Agent to another Namespace
* [potctl move microservice](potctl_move_microservice.md): Move a Microservice to another Agent in the same Namespace

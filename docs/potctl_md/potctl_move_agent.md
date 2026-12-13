---
title: "potctl move agent"
description: "Move an Agent to another Namespace. Usage, flags and examples of the potctl move agent command."
audience: operator
---

# potctl move agent

Move an Agent to another Namespace

## Synopsis

Move an Agent to another Namespace

```text
potctl move agent NAME DEST_NAMESPACE [flags]
```

## Examples

```bash
potctl move agent NAME DEST_NAMESPACE
```

## Options

```text
      --force   Move Agent even if it is running Microservices
  -h, --help    help for agent
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl move](potctl_move.md): Move an existing resource within the current Namespace

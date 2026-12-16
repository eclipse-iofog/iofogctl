---
title: "iofogctl move agent"
description: "Move an Agent to another Namespace. Usage, flags and examples of the iofogctl move agent command."
audience: operator
---

# iofogctl move agent

Move an Agent to another Namespace

## Synopsis

Move an Agent to another Namespace

```text
iofogctl move agent NAME DEST_NAMESPACE [flags]
```

## Examples

```bash
iofogctl move agent NAME DEST_NAMESPACE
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
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl move](iofogctl_move.md): Move an existing resource within the current Namespace

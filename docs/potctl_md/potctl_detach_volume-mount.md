---
title: "potctl detach volume-mount"
description: "Detach a Volume Mount from existing Agents. Usage, flags and examples of the potctl detach volume-mount command."
audience: operator
---

# potctl detach volume-mount

Detach a Volume Mount from existing Agents

## Synopsis

Detach a Volume Mount from existing Agents.

```text
potctl detach volume-mount NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
potctl detach volume-mount NAME AGENT_NAME1 AGENT_NAME2
```

## Options

```text
  -h, --help   help for volume-mount
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl detach](potctl_detach.md): Detach one resource from another

---
title: "iofogctl detach runtimeclass"
description: "Detach a RuntimeClass from existing Agents. Usage, flags and examples of the iofogctl detach runtimeclass command."
audience: operator
---

# iofogctl detach runtimeclass

Detach a RuntimeClass from existing Agents

## Synopsis

Detach a RuntimeClass from existing Agents.

```text
iofogctl detach runtimeclass NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
iofogctl detach runtimeclass NAME AGENT_NAME1 AGENT_NAME2
```

## Options

```text
  -h, --help   help for runtimeclass
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl detach](iofogctl_detach.md): Detach one resource from another

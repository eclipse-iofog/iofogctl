---
title: "iofogctl detach knowledge"
description: "Detach Knowledge from existing Agents. Usage, flags and examples of the iofogctl detach knowledge command."
audience: operator
---

# iofogctl detach knowledge

Detach Knowledge from existing Agents

## Synopsis

Detach Knowledge from existing Agents.

```text
iofogctl detach knowledge NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
iofogctl detach knowledge NAME AGENT_NAME1 AGENT_NAME2
```

## Options

```text
  -h, --help   help for knowledge
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl detach](iofogctl_detach.md): Detach one resource from another

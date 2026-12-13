---
title: "iofogctl detach model"
description: "Detach a Model from existing Agents. Usage, flags and examples of the iofogctl detach model command."
audience: operator
---

# iofogctl detach model

Detach a Model from existing Agents

## Synopsis

Detach a Model from existing Agents.

```text
iofogctl detach model NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
iofogctl detach model NAME AGENT_NAME1 AGENT_NAME2
```

## Options

```text
  -h, --help   help for model
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl detach](iofogctl_detach.md): Detach one resource from another

---
title: "iofogctl attach knowledge"
description: "Attach Knowledge to existing Agents. Usage, flags and examples of the iofogctl attach knowledge command."
audience: operator
---

# iofogctl attach knowledge

Attach Knowledge to existing Agents

## Synopsis

Attach Knowledge to existing Agents.

```text
iofogctl attach knowledge NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
iofogctl attach knowledge NAME AGENT_NAME1 AGENT_NAME2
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

* [iofogctl attach](iofogctl_attach.md): Attach one resource to another

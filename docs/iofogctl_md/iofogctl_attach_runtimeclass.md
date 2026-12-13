---
title: "iofogctl attach runtimeclass"
description: "Attach a RuntimeClass to existing Agents. Usage, flags and examples of the iofogctl attach runtimeclass command."
audience: operator
---

# iofogctl attach runtimeclass

Attach a RuntimeClass to existing Agents

## Synopsis

Attach a RuntimeClass to existing Agents. RuntimeClass can only be linked to edgelet agents.

```text
iofogctl attach runtimeclass NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
iofogctl attach runtimeclass NAME AGENT_NAME1 AGENT_NAME2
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

* [iofogctl attach](iofogctl_attach.md): Attach one resource to another

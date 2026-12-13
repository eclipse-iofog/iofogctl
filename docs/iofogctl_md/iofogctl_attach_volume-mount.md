---
title: "iofogctl attach volume-mount"
description: "Attach a Volume Mount to existing Agents. Usage, flags and examples of the iofogctl attach volume-mount command."
audience: operator
---

# iofogctl attach volume-mount

Attach a Volume Mount to existing Agents

## Synopsis

Attach a Volume Mount to existing Agents.

```text
iofogctl attach volume-mount NAME AGENT_NAME1 AGENT_NAME2 [flags]
```

## Examples

```bash
iofogctl attach volume-mount NAME AGENT_NAME1 AGENT_NAME2
```

## Options

```text
  -h, --help   help for volume-mount
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl attach](iofogctl_attach.md): Attach one resource to another

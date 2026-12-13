---
title: "iofogctl detach agent"
description: "Detach an Agent. Usage, flags and examples of the iofogctl detach agent command."
audience: operator
---

# iofogctl detach agent

Detach an Agent

## Synopsis

Detach an Agent.

The Agent will be deprovisioned from the Controller within the namespace.
The Agent will be removed from Controller.

You cannot detach unprovisioned Agents.

The Agent stack will not be uninstalled from the host.

```text
iofogctl detach agent NAME [flags]
```

## Examples

```bash
iofogctl detach agent NAME
```

## Options

```text
      --force   Detach Agent even if it is running Microservices
  -h, --help    help for agent
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl detach](iofogctl_detach.md): Detach one resource from another

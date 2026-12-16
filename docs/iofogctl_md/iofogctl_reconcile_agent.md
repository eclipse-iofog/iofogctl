---
title: "iofogctl reconcile agent"
description: "Reconcile fog router/NATS platform for an agent. Usage, flags and examples of the iofogctl reconcile agent command."
audience: operator
---

# iofogctl reconcile agent

Reconcile fog router/NATS platform for an agent

```text
iofogctl reconcile agent NAME [flags]
```

## Examples

```bash
iofogctl reconcile agent my-agent
```

## Options

```text
  -h, --help   help for agent
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl reconcile](iofogctl_reconcile.md): Retry async platform provisioning for an agent or service

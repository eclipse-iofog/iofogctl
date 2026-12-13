---
title: "iofogctl reconcile"
description: "Retry async platform provisioning for an agent or service. Usage, flags and examples of the iofogctl reconcile command."
audience: operator
---

# iofogctl reconcile

Retry async platform provisioning for an agent or service

## Synopsis

Enqueue a manual platform reconcile and wait for provisioning to complete.

## Options

```text
  -h, --help   help for reconcile
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads
* [iofogctl reconcile agent](iofogctl_reconcile_agent.md): Reconcile fog router/NATS platform for an agent
* [iofogctl reconcile service](iofogctl_reconcile_service.md): Reconcile service hub provisioning

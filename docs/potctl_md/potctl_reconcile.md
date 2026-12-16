---
title: "potctl reconcile"
description: "Retry async platform provisioning for an agent or service. Usage, flags and examples of the potctl reconcile command."
audience: operator
---

# potctl reconcile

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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads
* [potctl reconcile agent](potctl_reconcile_agent.md): Reconcile fog router/NATS platform for an agent
* [potctl reconcile service](potctl_reconcile_service.md): Reconcile service hub provisioning

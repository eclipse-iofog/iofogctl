---
title: "iofogctl reconcile service"
description: "Reconcile service hub provisioning. Usage, flags and examples of the iofogctl reconcile service command."
audience: operator
---

# iofogctl reconcile service

Reconcile service hub provisioning

```text
iofogctl reconcile service NAME [flags]
```

## Examples

```bash
iofogctl reconcile service my-service
```

## Options

```text
  -h, --help   help for service
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl reconcile](iofogctl_reconcile.md): Retry async platform provisioning for an agent or service

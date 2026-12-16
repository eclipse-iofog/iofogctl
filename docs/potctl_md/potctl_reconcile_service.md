---
title: "potctl reconcile service"
description: "Reconcile service hub provisioning. Usage, flags and examples of the potctl reconcile service command."
audience: operator
---

# potctl reconcile service

Reconcile service hub provisioning

```text
potctl reconcile service NAME [flags]
```

## Examples

```bash
potctl reconcile service my-service
```

## Options

```text
  -h, --help   help for service
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl reconcile](potctl_reconcile.md): Retry async platform provisioning for an agent or service

---
title: "potctl nats accounts"
description: "NATS account operations. Usage, flags and examples of the potctl nats accounts command."
audience: operator
---

# potctl nats accounts

NATS account operations

## Synopsis

NATS-specific account actions for applications.

## Examples

```bash
potctl nats accounts ensure my-application --nats-rule default-account-rule
```

## Options

```text
  -h, --help   help for accounts
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl nats](potctl_nats.md): Manage NATS resources
* [potctl nats accounts ensure](potctl_nats_accounts_ensure.md): Ensure NATS account for application

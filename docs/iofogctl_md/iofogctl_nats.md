---
title: "iofogctl nats"
description: "Manage NATS resources. Usage, flags and examples of the iofogctl nats command."
audience: operator
---

# iofogctl nats

Manage NATS resources

## Synopsis

Manage NATS-specific operations exposed by Controller APIs. Use get/describe/deploy/delete for CRUD-style NATS resources.

## Examples

```bash
iofogctl nats operator describe
iofogctl nats accounts ensure my-app --nats-rule default-account-rule
iofogctl nats users create my-app service-user
iofogctl nats users creds my-app service-user
```

## Options

```text
  -h, --help   help for nats
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads
* [iofogctl nats accounts](iofogctl_nats_accounts.md): NATS account operations
* [iofogctl nats operator](iofogctl_nats_operator.md): NATS operator operations
* [iofogctl nats users](iofogctl_nats_users.md): NATS user operations

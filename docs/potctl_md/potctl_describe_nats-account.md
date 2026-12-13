---
title: "potctl describe nats-account"
description: "Get detailed information about a NATS account. Usage, flags and examples of the potctl describe nats-account command."
audience: operator
---

# potctl describe nats-account

Get detailed information about a NATS account

## Synopsis

Get detailed information about a NATS account.

```text
potctl describe nats-account APP_NAME [flags]
```

## Options

```text
  -h, --help            help for nats-account
      --jwt             Output decoded JWT payload only
      --output string   Output format: yaml|json|wide (default "yaml")
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl describe](potctl_describe.md): Get detailed information about an existing resource

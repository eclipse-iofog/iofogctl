---
title: "iofogctl describe nats-user"
description: "Get detailed information about a NATS user. Usage, flags and examples of the iofogctl describe nats-user command."
audience: operator
---

# iofogctl describe nats-user

Get detailed information about a NATS user

## Synopsis

Get detailed information about a NATS user.

```text
iofogctl describe nats-user APP_NAME USER_NAME [flags]
```

## Options

```text
  -h, --help            help for nats-user
      --jwt             Output decoded JWT payload only
      --output string   Output format: yaml|json|wide (default "yaml")
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl describe](iofogctl_describe.md): Get detailed information about an existing resource

---
title: "potctl nats accounts ensure"
description: "Ensure NATS account for application. Usage, flags and examples of the potctl nats accounts ensure command."
audience: operator
---

# potctl nats accounts ensure

Ensure NATS account for application

```text
potctl nats accounts ensure APP_NAME [flags]
```

## Options

```text
  -h, --help               help for ensure
      --nats-rule string   NATS account rule name
      --output string      Output format: yaml|json|wide (default "yaml")
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl nats accounts](potctl_nats_accounts.md): NATS account operations

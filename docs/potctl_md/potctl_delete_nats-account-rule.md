---
title: "potctl delete nats-account-rule"
description: "Delete a NATS account rule. Usage, flags and examples of the potctl delete nats-account-rule command."
audience: operator
---

# potctl delete nats-account-rule

Delete a NATS account rule

## Synopsis

Delete a NATS account rule from the Controller.

```text
potctl delete nats-account-rule NAME [flags]
```

## Examples

```bash
potctl delete nats-account-rule NAME
```

## Options

```text
  -h, --help   help for nats-account-rule
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
      --delete-namespace   Also delete the Kubernetes namespace (never deletes "default")
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

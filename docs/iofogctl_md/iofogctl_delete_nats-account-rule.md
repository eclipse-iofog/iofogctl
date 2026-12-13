---
title: "iofogctl delete nats-account-rule"
description: "Delete a NATS account rule. Usage, flags and examples of the iofogctl delete nats-account-rule command."
audience: operator
---

# iofogctl delete nats-account-rule

Delete a NATS account rule

## Synopsis

Delete a NATS account rule from the Controller.

```text
iofogctl delete nats-account-rule NAME [flags]
```

## Examples

```bash
iofogctl delete nats-account-rule NAME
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
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl delete](iofogctl_delete.md): Delete an existing resource

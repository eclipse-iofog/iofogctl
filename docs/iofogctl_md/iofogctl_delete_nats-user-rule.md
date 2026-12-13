---
title: "iofogctl delete nats-user-rule"
description: "Delete a NATS user rule. Usage, flags and examples of the iofogctl delete nats-user-rule command."
audience: operator
---

# iofogctl delete nats-user-rule

Delete a NATS user rule

## Synopsis

Delete a NATS user rule from the Controller.

```text
iofogctl delete nats-user-rule NAME [flags]
```

## Examples

```bash
iofogctl delete nats-user-rule NAME
```

## Options

```text
  -h, --help   help for nats-user-rule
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

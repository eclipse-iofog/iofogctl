---
title: "iofogctl delete application-template"
description: "Delete an application-template. Usage, flags and examples of the iofogctl delete application-template command."
audience: operator
---

# iofogctl delete application-template

Delete an application-template

## Synopsis

Delete an application-template

```text
iofogctl delete application-template NAME [flags]
```

## Examples

```bash
iofogctl delete application-template NAME
```

## Options

```text
  -h, --help   help for application-template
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

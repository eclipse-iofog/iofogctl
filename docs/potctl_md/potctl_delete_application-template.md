---
title: "potctl delete application-template"
description: "Delete an application-template. Usage, flags and examples of the potctl delete application-template command."
audience: operator
---

# potctl delete application-template

Delete an application-template

## Synopsis

Delete an application-template

```text
potctl delete application-template NAME [flags]
```

## Examples

```bash
potctl delete application-template NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

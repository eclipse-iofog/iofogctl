---
title: "potctl delete certificate"
description: "Delete a Certificate. Usage, flags and examples of the potctl delete certificate command."
audience: operator
---

# potctl delete certificate

Delete a Certificate

## Synopsis

Delete a Certificate from the Controller.

```text
potctl delete certificate NAME [flags]
```

## Examples

```bash
potctl delete certificate NAME
```

## Options

```text
  -h, --help   help for certificate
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

---
title: "iofogctl delete certificate"
description: "Delete a Certificate. Usage, flags and examples of the iofogctl delete certificate command."
audience: operator
---

# iofogctl delete certificate

Delete a Certificate

## Synopsis

Delete a Certificate from the Controller.

```text
iofogctl delete certificate NAME [flags]
```

## Examples

```bash
iofogctl delete certificate NAME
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
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl delete](iofogctl_delete.md): Delete an existing resource

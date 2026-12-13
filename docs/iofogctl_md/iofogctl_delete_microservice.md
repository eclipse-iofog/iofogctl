---
title: "iofogctl delete microservice"
description: "Delete a Microservice. Usage, flags and examples of the iofogctl delete microservice command."
audience: operator
---

# iofogctl delete microservice

Delete a Microservice

## Synopsis

Delete a Microservice

```text
iofogctl delete microservice NAME [flags]
```

## Examples

```bash
iofogctl delete microservice NAME
```

## Options

```text
  -h, --help   help for microservice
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

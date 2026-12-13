---
title: "iofogctl delete microservice-template"
description: "Delete a Microservice Template. Usage, flags and examples of the iofogctl delete microservice-template command."
audience: operator
---

# iofogctl delete microservice-template

Delete a Microservice Template

## Synopsis

Delete a Microservice Template from the Controller.

```text
iofogctl delete microservice-template NAME [flags]
```

## Examples

```bash
iofogctl delete microservice-template NAME
```

## Options

```text
  -h, --help   help for microservice-template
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

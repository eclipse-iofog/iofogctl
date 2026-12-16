---
title: "potctl delete microservice-template"
description: "Delete a Microservice Template. Usage, flags and examples of the potctl delete microservice-template command."
audience: operator
---

# potctl delete microservice-template

Delete a Microservice Template

## Synopsis

Delete a Microservice Template from the Controller.

```text
potctl delete microservice-template NAME [flags]
```

## Examples

```bash
potctl delete microservice-template NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl delete](potctl_delete.md): Delete an existing resource

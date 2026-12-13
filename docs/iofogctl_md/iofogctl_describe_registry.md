---
title: "iofogctl describe registry"
description: "Get detailed information about a Microservice Registry. Usage, flags and examples of the iofogctl describe registry command."
audience: operator
---

# iofogctl describe registry

Get detailed information about a Microservice Registry

## Synopsis

Get detailed information about a Microservice Registry.

```text
iofogctl describe registry NAME [flags]
```

## Examples

```bash
iofogctl describe registry NAME
```

## Options

```text
  -h, --help                 help for registry
  -o, --output-file string   YAML output file
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl describe](iofogctl_describe.md): Get detailed information about an existing resource

---
title: "potctl describe registry"
description: "Get detailed information about a Microservice Registry. Usage, flags and examples of the potctl describe registry command."
audience: operator
---

# potctl describe registry

Get detailed information about a Microservice Registry

## Synopsis

Get detailed information about a Microservice Registry.

```text
potctl describe registry NAME [flags]
```

## Examples

```bash
potctl describe registry NAME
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl describe](potctl_describe.md): Get detailed information about an existing resource

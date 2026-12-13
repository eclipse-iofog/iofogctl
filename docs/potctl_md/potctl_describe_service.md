---
title: "potctl describe service"
description: "Get detailed information about a Service. Usage, flags and examples of the potctl describe service command."
audience: operator
---

# potctl describe service

Get detailed information about a Service

## Synopsis

Get detailed information about a Service.

```text
potctl describe service NAME [flags]
```

## Examples

```bash
potctl describe service NAME
```

## Options

```text
  -h, --help                 help for service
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

---
title: "potctl describe microservice"
description: "Get detailed information about a Microservice. Usage, flags and examples of the potctl describe microservice command."
audience: operator
---

# potctl describe microservice

Get detailed information about a Microservice

## Synopsis

Get detailed information about a Microservice.

```text
potctl describe microservice NAME [flags]
```

## Examples

```bash
potctl describe microservice NAME
```

## Options

```text
  -h, --help                 help for microservice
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

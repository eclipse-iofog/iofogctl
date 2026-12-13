---
title: "potctl describe application"
description: "Get detailed information about an Application. Usage, flags and examples of the potctl describe application command."
audience: operator
---

# potctl describe application

Get detailed information about an Application

## Synopsis

Get detailed information about an Application.

```text
potctl describe application NAME [flags]
```

## Examples

```bash
potctl describe application NAME
```

## Options

```text
  -h, --help                 help for application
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

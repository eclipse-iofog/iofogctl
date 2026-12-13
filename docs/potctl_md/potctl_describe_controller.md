---
title: "potctl describe controller"
description: "Get detailed information about a Controller. Usage, flags and examples of the potctl describe controller command."
audience: operator
---

# potctl describe controller

Get detailed information about a Controller

## Synopsis

Get detailed information about a named Controller.

```text
potctl describe controller NAME [flags]
```

## Examples

```bash
potctl describe controller NAME
```

## Options

```text
  -h, --help                 help for controller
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

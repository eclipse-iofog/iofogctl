---
title: "potctl describe namespace"
description: "Get detailed information about a Namespace. Usage, flags and examples of the potctl describe namespace command."
audience: operator
---

# potctl describe namespace

Get detailed information about a Namespace

## Synopsis

Get detailed information about a Namespace.

```text
potctl describe namespace NAME [flags]
```

## Examples

```bash
potctl describe namespace NAME
```

## Options

```text
  -h, --help                 help for namespace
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

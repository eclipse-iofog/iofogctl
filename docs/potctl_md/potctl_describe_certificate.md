---
title: "potctl describe certificate"
description: "Get detailed information about a Certificate. Usage, flags and examples of the potctl describe certificate command."
audience: operator
---

# potctl describe certificate

Get detailed information about a Certificate

## Synopsis

Get detailed information about a Certificate.

```text
potctl describe certificate NAME [flags]
```

## Examples

```bash
potctl describe certificate NAME
```

## Options

```text
  -h, --help                 help for certificate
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

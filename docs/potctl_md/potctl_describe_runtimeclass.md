---
title: "potctl describe runtimeclass"
description: "Get detailed information about a RuntimeClass. Usage, flags and examples of the potctl describe runtimeclass command."
audience: operator
---

# potctl describe runtimeclass

Get detailed information about a RuntimeClass

## Synopsis

Get detailed information about a RuntimeClass.

```text
potctl describe runtimeclass NAME [flags]
```

## Examples

```bash
potctl describe runtimeclass NAME
```

## Options

```text
  -h, --help                 help for runtimeclass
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

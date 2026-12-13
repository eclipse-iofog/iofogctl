---
title: "potctl describe application-template"
description: "Get detailed information about an Application Template. Usage, flags and examples of the potctl describe application-template command."
audience: operator
---

# potctl describe application-template

Get detailed information about an Application Template

## Synopsis

Get detailed information about an Application Template.

```text
potctl describe application-template NAME [flags]
```

## Examples

```bash
potctl describe application-template NAME
```

## Options

```text
  -h, --help                 help for application-template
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

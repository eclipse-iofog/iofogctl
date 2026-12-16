---
title: "iofogctl describe secret"
description: "Get detailed information about a Secret. Usage, flags and examples of the iofogctl describe secret command."
audience: operator
---

# iofogctl describe secret

Get detailed information about a Secret

## Synopsis

Get detailed information about a Secret.

```text
iofogctl describe secret NAME [flags]
```

## Examples

```bash
iofogctl describe secret NAME
```

## Options

```text
  -h, --help                 help for secret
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

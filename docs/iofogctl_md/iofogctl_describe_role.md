---
title: "iofogctl describe role"
description: "Get detailed information about a Role. Usage, flags and examples of the iofogctl describe role command."
audience: operator
---

# iofogctl describe role

Get detailed information about a Role

## Synopsis

Get detailed information about a Role.

```text
iofogctl describe role NAME [flags]
```

## Examples

```bash
iofogctl describe role NAME
```

## Options

```text
  -h, --help                 help for role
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

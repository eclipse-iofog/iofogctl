---
title: "iofogctl describe rolebinding"
description: "Get detailed information about a RoleBinding. Usage, flags and examples of the iofogctl describe rolebinding command."
audience: operator
---

# iofogctl describe rolebinding

Get detailed information about a RoleBinding

## Synopsis

Get detailed information about a RoleBinding.

```text
iofogctl describe rolebinding NAME [flags]
```

## Examples

```bash
iofogctl describe rolebinding NAME
```

## Options

```text
  -h, --help                 help for rolebinding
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

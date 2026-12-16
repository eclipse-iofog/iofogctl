---
title: "iofogctl describe volume-mount"
description: "Get detailed information about a Volume Mount. Usage, flags and examples of the iofogctl describe volume-mount command."
audience: operator
---

# iofogctl describe volume-mount

Get detailed information about a Volume Mount

## Synopsis

Get detailed information about a Volume Mount.

```text
iofogctl describe volume-mount NAME [flags]
```

## Examples

```bash
iofogctl describe volume-mount NAME
```

## Options

```text
  -h, --help                 help for volume-mount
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

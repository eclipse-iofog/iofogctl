---
title: "iofogctl describe controlplane"
description: "Get detailed information about a Control Plane. Usage, flags and examples of the iofogctl describe controlplane command."
audience: operator
---

# iofogctl describe controlplane

Get detailed information about a Control Plane

## Synopsis

Get detailed information about the Control Plane in a single Namespace.

```text
iofogctl describe controlplane [flags]
```

## Examples

```bash
iofogctl describe controlplane
```

## Options

```text
  -h, --help                 help for controlplane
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

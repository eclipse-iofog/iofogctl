---
title: "iofogctl describe microservice"
description: "Get detailed information about a Microservice. Usage, flags and examples of the iofogctl describe microservice command."
audience: operator
---

# iofogctl describe microservice

Get detailed information about a Microservice

## Synopsis

Get detailed information about a Microservice.

```text
iofogctl describe microservice NAME [flags]
```

## Examples

```bash
iofogctl describe microservice NAME
```

## Options

```text
  -h, --help                 help for microservice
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

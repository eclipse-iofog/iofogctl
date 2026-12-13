---
title: "potctl describe agent"
description: "Get detailed information about an Agent. Usage, flags and examples of the potctl describe agent command."
audience: operator
---

# potctl describe agent

Get detailed information about an Agent

## Synopsis

Get detailed information about a named Agent.

```text
potctl describe agent NAME [flags]
```

## Examples

```bash
potctl describe agent NAME
```

## Options

```text
      --detached             Specify command is to run against detached resources
  -h, --help                 help for agent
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

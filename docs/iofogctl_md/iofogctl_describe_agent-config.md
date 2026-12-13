---
title: "iofogctl describe agent-config"
description: "Get detailed information about an Agent's configuration. Usage, flags and examples of the iofogctl describe agent-config command."
audience: operator
---

# iofogctl describe agent-config

Get detailed information about an Agent's configuration

## Synopsis

Get detailed information about an Agent's configuration.

```text
iofogctl describe agent-config NAME [flags]
```

## Examples

```bash
iofogctl describe agent-config NAME
```

## Options

```text
  -h, --help                 help for agent-config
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

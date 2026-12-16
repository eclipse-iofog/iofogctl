---
title: "potctl prune agent"
description: "Remove all dangling images from Agent. Usage, flags and examples of the potctl prune agent command."
audience: operator
---

# potctl prune agent

Remove all dangling images from Agent

## Synopsis

Remove all the images which are not used by existing containers on the specified Agent

```text
potctl prune agent NAME [flags]
```

## Examples

```bash
potctl prune agent NAME
```

## Options

```text
      --detached   Specify command is to run against detached resources
  -h, --help       help for agent
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl prune](potctl_prune.md): Remove unused data from resources

---
title: "iofogctl prune agent"
description: "Remove all dangling images from Agent. Usage, flags and examples of the iofogctl prune agent command."
audience: operator
---

# iofogctl prune agent

Remove all dangling images from Agent

## Synopsis

Remove all the images which are not used by existing containers on the specified Agent

```text
iofogctl prune agent NAME [flags]
```

## Examples

```bash
iofogctl prune agent NAME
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
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl prune](iofogctl_prune.md): Remove unused data from resources

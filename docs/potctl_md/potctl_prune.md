---
title: "potctl prune"
description: "Remove unused data from resources. Usage, flags and examples of the potctl prune command."
audience: operator
---

# potctl prune

Remove unused data from resources

## Synopsis

Remove unused data, such as dangling images, from resources.

## Options

```text
  -h, --help   help for prune
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads
* [potctl prune agent](potctl_prune_agent.md): Remove all dangling images from Agent

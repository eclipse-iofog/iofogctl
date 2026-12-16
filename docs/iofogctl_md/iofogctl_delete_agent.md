---
title: "iofogctl delete agent"
description: "Delete an Agent. Usage, flags and examples of the iofogctl delete agent command."
audience: operator
---

# iofogctl delete agent

Delete an Agent

## Synopsis

Delete an Agent.

The Agent will be unprovisioned from the Controller within the namespace.

The Agent stack will be uninstalled from the host.

If you wish to not remove the Agent stack from the host, please use iofogctl detach agent

```text
iofogctl delete agent NAME [flags]
```

## Examples

```bash
iofogctl delete agent NAME
```

## Options

```text
      --detached   Specify command is to run against detached resources
      --force      Remove even if there are still Microservices running on the Agent
  -h, --help       help for agent
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
      --delete-namespace   Also delete the Kubernetes namespace (never deletes "default")
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl delete](iofogctl_delete.md): Delete an existing resource

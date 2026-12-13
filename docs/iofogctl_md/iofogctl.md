---
title: "iofogctl"
description: "Install, configure and operate control planes, edge nodes and workloads. Usage, flags and examples of the iofogctl command."
audience: operator
---

# iofogctl

Install, configure and operate control planes, edge nodes and workloads

## Synopsis

iofogctl installs and operates control planes, edge nodes (Agents) and the workloads that run on them.

Most resources are described in YAML files and created or updated with "iofogctl deploy -f FILE".

```text
iofogctl [flags]
```

## Options

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -h, --help               help for iofogctl
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl attach](iofogctl_attach.md): Attach one resource to another
* [iofogctl completion](iofogctl_completion.md): Generate the autocompletion script for the specified shell
* [iofogctl configure](iofogctl_configure.md): Configure iofogctl or existing resources
* [iofogctl connect](iofogctl_connect.md): Connect to an existing Control Plane
* [iofogctl create](iofogctl_create.md): Create a resource
* [iofogctl delete](iofogctl_delete.md): Delete an existing resource
* [iofogctl deploy](iofogctl_deploy.md): Create or update resources from a YAML file
* [iofogctl describe](iofogctl_describe.md): Get detailed information about an existing resource
* [iofogctl detach](iofogctl_detach.md): Detach one resource from another
* [iofogctl disconnect](iofogctl_disconnect.md): Disconnect from a Control Plane
* [iofogctl exec](iofogctl_exec.md): Open an exec session on a resource
* [iofogctl get](iofogctl_get.md): Get information of existing resources
* [iofogctl logs](iofogctl_logs.md): Get log contents of deployed resource
* [iofogctl move](iofogctl_move.md): Move an existing resource within the current Namespace
* [iofogctl nats](iofogctl_nats.md): Manage NATS resources
* [iofogctl prune](iofogctl_prune.md): Remove unused data from resources
* [iofogctl rebuild](iofogctl_rebuild.md): Rebuild a microservice or system microservice
* [iofogctl reconcile](iofogctl_reconcile.md): Retry async platform provisioning for an agent or service
* [iofogctl rollback](iofogctl_rollback.md): Roll back an Agent
* [iofogctl start](iofogctl_start.md): Start a resource
* [iofogctl stop](iofogctl_stop.md): Stop a resource
* [iofogctl upgrade](iofogctl_upgrade.md): Upgrade an Agent
* [iofogctl version](iofogctl_version.md): Get CLI application version
* [iofogctl view](iofogctl_view.md): Open EdgeOps Console

---
title: "potctl"
description: "Install, configure and operate control planes, edge nodes and workloads. Usage, flags and examples of the potctl command."
audience: operator
---

# potctl

Install, configure and operate control planes, edge nodes and workloads

## Synopsis

potctl installs and operates control planes, edge nodes (Agents) and the workloads that run on them.

Most resources are described in YAML files and created or updated with "potctl deploy -f FILE".

```text
potctl [flags]
```

## Options

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -h, --help               help for potctl
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl attach](potctl_attach.md): Attach one resource to another
* [potctl completion](potctl_completion.md): Generate the autocompletion script for the specified shell
* [potctl configure](potctl_configure.md): Configure potctl or existing resources
* [potctl connect](potctl_connect.md): Connect to an existing Control Plane
* [potctl create](potctl_create.md): Create a resource
* [potctl delete](potctl_delete.md): Delete an existing resource
* [potctl deploy](potctl_deploy.md): Create or update resources from a YAML file
* [potctl describe](potctl_describe.md): Get detailed information about an existing resource
* [potctl detach](potctl_detach.md): Detach one resource from another
* [potctl disconnect](potctl_disconnect.md): Disconnect from a Control Plane
* [potctl exec](potctl_exec.md): Open an exec session on a resource
* [potctl get](potctl_get.md): Get information of existing resources
* [potctl logs](potctl_logs.md): Get log contents of deployed resource
* [potctl move](potctl_move.md): Move an existing resource within the current Namespace
* [potctl nats](potctl_nats.md): Manage NATS resources
* [potctl prune](potctl_prune.md): Remove unused data from resources
* [potctl rebuild](potctl_rebuild.md): Rebuild a microservice or system microservice
* [potctl reconcile](potctl_reconcile.md): Retry async platform provisioning for an agent or service
* [potctl rollback](potctl_rollback.md): Roll back an Agent
* [potctl start](potctl_start.md): Start a resource
* [potctl stop](potctl_stop.md): Stop a resource
* [potctl upgrade](potctl_upgrade.md): Upgrade an Agent
* [potctl version](potctl_version.md): Get CLI application version
* [potctl view](potctl_view.md): Open EdgeOps Console

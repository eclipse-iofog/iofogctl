---
title: "iofogctl get"
description: "Get information of existing resources. Usage, flags and examples of the iofogctl get command."
audience: operator
---

# iofogctl get

Get information of existing resources

## Synopsis

Get information of existing resources.

Resources like Agents will require a working Controller in the namespace to display all information.

```text
iofogctl get RESOURCE [NAME] [flags]
```

## Examples

```bash
iofogctl get all
             namespaces
             controllers
             agents
             application-templates
             applications
             system-applications
             microservices
             system-microservices
             catalog
             registries
             volumes
             secrets
             configmaps
             services
             volume-mounts
             certificates
             roles
             rolebindings
             serviceaccounts
             nats-accounts
             nats-users
             nats-account-rules
             nats-user-rules
             auth-groups
             auth-group NAME
             knowledge
             models
             runtimeclass
             microservice-templates
```

## Options

```text
      --detached   Specify command is to run against detached resources
  -h, --help       help for get
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads

---
title: "iofogctl configure"
description: "Configure iofogctl or existing resources. Usage, flags and examples of the iofogctl configure command."
audience: operator
---

# iofogctl configure

Configure iofogctl or existing resources

## Synopsis

Configure iofogctl or existing resources.

If you would like to replace the host value of Remote Controllers or Agents, you should delete and redeploy those resources.

```text
iofogctl configure RESOURCE NAME [flags]
```

## Examples

```bash
iofogctl configure current-namespace NAME

iofogctl configure controller  NAME --user USER --key KEYFILE --port PORTNUM
                   controllers
                   agent
                   agents
				   controlplane

iofogctl configure controlplane --kube FILE
```

## Options

```text
      --ca string       Path to PEM CA certificate for controller TLS (persisted to namespace config)
      --ca-b64 string   Base64-encoded PEM CA certificate for controller TLS (persisted to namespace config)
      --detached        Specify command is to run against detached resources
  -h, --help            help for configure
      --key string      Path to private SSH key
      --kube string     Path to Kubernetes configuration file
      --port int        Port number that iofogctl uses to SSH into remote hosts
      --user string     Username of remote host
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads
* [iofogctl configure auth-group](iofogctl_configure_auth-group.md): Update an embedded auth group

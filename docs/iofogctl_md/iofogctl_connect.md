---
title: "iofogctl connect"
description: "Connect to an existing Control Plane. Usage, flags and examples of the iofogctl connect command."
audience: operator
---

# iofogctl connect

Connect to an existing Control Plane

## Synopsis

Connect to an existing Control Plane.

This command must be executed within an empty or non-existent Namespace.
All resources provisioned with the corresponding Control Plane will become visible under the Namespace.
Visit https://iofog.org to view all YAML specifications usable with this command.

```text
iofogctl connect [flags]
```

## Examples

```bash
iofogctl connect -f controlplane.yaml

iofogctl connect --email EMAIL --pass PASSWORD --kube     FILE 
                 --email EMAIL --pass PASSWORD --ecn-addr ENDPOINT --name NAME

iofogctl connect --generate
```

## Options

```text
      --b64               Indicate whether input password (--pass) is base64 encoded or not
      --ca string         Path to PEM CA certificate for controller TLS (persisted to namespace config)
      --ca-b64 string     Base64-encoded PEM CA certificate for controller TLS (persisted to namespace config)
      --ecn-addr string   URL of the cluster's Controller to connect to
      --email string      Controller user email address
  -f, --file string       YAML file with the resources to deploy
      --force             Overwrite existing Namespace
      --generate          Generate a connection string that can be used to connect to this cluster
  -h, --help              help for connect
      --kube string       Kubernetes config file. Typically ~/.kube/config
      --name string       Name you would like to assign to Controller
      --pass string       Controller user password
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads

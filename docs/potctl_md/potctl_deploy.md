---
title: "potctl deploy"
description: "Create or update resources from a YAML file. Usage, flags and examples of the potctl deploy command."
audience: operator
---

# potctl deploy

Create or update resources from a YAML file

## Synopsis

Create or update the resources described in a YAML file.

One file can hold several documents of different kinds. potctl applies them in dependency order, not file order, so a Secret is created before the workload that uses it.
Visit https://docs.datasance.com to view all YAML specifications usable with this command.

```text
potctl deploy [flags]
```

## Examples

```bash
potctl deploy -f ecn.yaml
          application-template.yaml
          application.yaml
          microservice.yaml
          catalog.yaml
          model.yaml
          knowledge.yaml
          runtimeclass.yaml
          microservice-template.yaml
          volume.yaml
          secret.yaml
          configmap.yaml
          service.yaml
          volume-mount.yaml
```

## Options

```text
  -f, --file string         YAML file with the resources to deploy
  -h, --help                help for deploy
      --no-cache            Disable caching for OfflineImage images after download
      --patch-knowledge     Patch only spec.knowledge on Microservice YAML (catalog PATCH). Controller rebuilds on empty↔non-empty catalog or bindPath/permissions change; item-only changes do not rebuild. Combinable with --patch-model.
      --patch-model         Patch only spec.models on Microservice YAML (catalog PATCH). Controller decides whether the workload is rebuilt.
      --transfer-pool int   Maximum number of concurrent OfflineImage transfers (default 2)
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads

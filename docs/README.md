---
title: potctl reference
description: Reference for potctl, the PoT command-line tool. Every command with its flags, and every YAML kind that potctl deploy accepts.
audience: operator
---

# potctl reference

potctl installs and operates PoT control planes, Edgelet nodes and the workloads that run on them. This reference has two parts.

## YAML kinds

You describe most resources in YAML files and apply them with `potctl deploy -f FILE`. One file can hold several documents; potctl sorts them by kind before it applies them, so Secrets come before the workloads that use them. Each page lists the fields of one kind, which fields are required, and what `potctl describe` adds.

- Control plane: [Kubernetes](yaml/kubernetes-control-plane.md), [remote](yaml/remote-control-plane.md), [local](yaml/local-control-plane.md)
- Edgelet nodes: [Agent](yaml/agent.md), [LocalAgent](yaml/local-agent.md), [AgentConfig](yaml/agent-config.md)
- Workloads: [Application](yaml/application.md), [Microservice](yaml/microservice.md), [ApplicationTemplate](yaml/application-template.md), [MicroserviceTemplate](yaml/microservice-template.md)
- Configuration: [Registry](yaml/registry.md), [CatalogItem](yaml/catalog-item.md), [Model](yaml/model.md), [Knowledge](yaml/knowledge.md), [RuntimeClass](yaml/runtime-class.md), [ConfigMap](yaml/config-map.md), [Secret](yaml/secret.md), [CertificateAuthority](yaml/certificate-authority.md), [Certificate](yaml/certificate.md), [Volume](yaml/volume.md), [VolumeMount](yaml/volume-mount.md), [OfflineImage](yaml/offline-image.md)
- Network: [Service](yaml/service.md)
- Message bus: [NatsAccountRule](yaml/nats-account-rule.md), [NatsUserRule](yaml/nats-user-rule.md)
- Access control: [Role](yaml/role.md), [RoleBinding](yaml/role-binding.md), [ServiceAccount](yaml/service-account.md)

The Edgelet node kind is called `Agent` in YAML and in commands such as `potctl get agents`.

## Commands

The command pages are generated from the CLI's own help text, so they match the binary they were built from. Start at [potctl](potctl_md/potctl.md) for the global flags and the list of commands, or go straight to [potctl deploy](potctl_md/potctl_deploy.md).

## Other files in this folder

- `operators/`: longer operator guides kept in the repo. They are not published on the docs site.
- `iofogctl_md/`: the same command reference for the Eclipse ioFog binary.

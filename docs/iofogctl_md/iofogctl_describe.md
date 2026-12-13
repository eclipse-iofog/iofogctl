---
title: "iofogctl describe"
description: "Get detailed information about an existing resource. Usage, flags and examples of the iofogctl describe command."
audience: operator
---

# iofogctl describe

Get detailed information about an existing resource

## Synopsis

Get detailed information about an existing resource.
 
Most resources require a working Controller in the Namespace in order to be described.

## Options

```text
  -h, --help                 help for describe
  -o, --output-file string   YAML output file
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads
* [iofogctl describe agent](iofogctl_describe_agent.md): Get detailed information about an Agent
* [iofogctl describe agent-config](iofogctl_describe_agent-config.md): Get detailed information about an Agent's configuration
* [iofogctl describe application](iofogctl_describe_application.md): Get detailed information about an Application
* [iofogctl describe application-template](iofogctl_describe_application-template.md): Get detailed information about an Application Template
* [iofogctl describe certificate](iofogctl_describe_certificate.md): Get detailed information about a Certificate
* [iofogctl describe configmap](iofogctl_describe_configmap.md): Get detailed information about a ConfigMap
* [iofogctl describe controller](iofogctl_describe_controller.md): Get detailed information about a Controller
* [iofogctl describe controlplane](iofogctl_describe_controlplane.md): Get detailed information about a Control Plane
* [iofogctl describe knowledge](iofogctl_describe_knowledge.md): Get detailed information about Knowledge
* [iofogctl describe microservice](iofogctl_describe_microservice.md): Get detailed information about a Microservice
* [iofogctl describe microservice-template](iofogctl_describe_microservice-template.md): Get detailed information about a Microservice Template
* [iofogctl describe model](iofogctl_describe_model.md): Get detailed information about a Model
* [iofogctl describe namespace](iofogctl_describe_namespace.md): Get detailed information about a Namespace
* [iofogctl describe nats-account](iofogctl_describe_nats-account.md): Get detailed information about a NATS account
* [iofogctl describe nats-account-rule](iofogctl_describe_nats-account-rule.md): Get detailed information about a NATS account rule
* [iofogctl describe nats-user](iofogctl_describe_nats-user.md): Get detailed information about a NATS user
* [iofogctl describe nats-user-rule](iofogctl_describe_nats-user-rule.md): Get detailed information about a NATS user rule
* [iofogctl describe registry](iofogctl_describe_registry.md): Get detailed information about a Microservice Registry
* [iofogctl describe role](iofogctl_describe_role.md): Get detailed information about a Role
* [iofogctl describe rolebinding](iofogctl_describe_rolebinding.md): Get detailed information about a RoleBinding
* [iofogctl describe runtimeclass](iofogctl_describe_runtimeclass.md): Get detailed information about a RuntimeClass
* [iofogctl describe secret](iofogctl_describe_secret.md): Get detailed information about a Secret
* [iofogctl describe service](iofogctl_describe_service.md): Get detailed information about a Service
* [iofogctl describe serviceaccount](iofogctl_describe_serviceaccount.md): Get detailed information about a ServiceAccount
* [iofogctl describe system-microservice](iofogctl_describe_system-microservice.md): Get detailed information about a System Microservice
* [iofogctl describe volume](iofogctl_describe_volume.md): Get detailed information about a Volume
* [iofogctl describe volume-mount](iofogctl_describe_volume-mount.md): Get detailed information about a Volume Mount

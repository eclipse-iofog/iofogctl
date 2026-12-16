---
title: "potctl describe"
description: "Get detailed information about an existing resource. Usage, flags and examples of the potctl describe command."
audience: operator
---

# potctl describe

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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads
* [potctl describe agent](potctl_describe_agent.md): Get detailed information about an Agent
* [potctl describe agent-config](potctl_describe_agent-config.md): Get detailed information about an Agent's configuration
* [potctl describe application](potctl_describe_application.md): Get detailed information about an Application
* [potctl describe application-template](potctl_describe_application-template.md): Get detailed information about an Application Template
* [potctl describe certificate](potctl_describe_certificate.md): Get detailed information about a Certificate
* [potctl describe configmap](potctl_describe_configmap.md): Get detailed information about a ConfigMap
* [potctl describe controller](potctl_describe_controller.md): Get detailed information about a Controller
* [potctl describe controlplane](potctl_describe_controlplane.md): Get detailed information about a Control Plane
* [potctl describe knowledge](potctl_describe_knowledge.md): Get detailed information about Knowledge
* [potctl describe microservice](potctl_describe_microservice.md): Get detailed information about a Microservice
* [potctl describe microservice-template](potctl_describe_microservice-template.md): Get detailed information about a Microservice Template
* [potctl describe model](potctl_describe_model.md): Get detailed information about a Model
* [potctl describe namespace](potctl_describe_namespace.md): Get detailed information about a Namespace
* [potctl describe nats-account](potctl_describe_nats-account.md): Get detailed information about a NATS account
* [potctl describe nats-account-rule](potctl_describe_nats-account-rule.md): Get detailed information about a NATS account rule
* [potctl describe nats-user](potctl_describe_nats-user.md): Get detailed information about a NATS user
* [potctl describe nats-user-rule](potctl_describe_nats-user-rule.md): Get detailed information about a NATS user rule
* [potctl describe registry](potctl_describe_registry.md): Get detailed information about a Microservice Registry
* [potctl describe role](potctl_describe_role.md): Get detailed information about a Role
* [potctl describe rolebinding](potctl_describe_rolebinding.md): Get detailed information about a RoleBinding
* [potctl describe runtimeclass](potctl_describe_runtimeclass.md): Get detailed information about a RuntimeClass
* [potctl describe secret](potctl_describe_secret.md): Get detailed information about a Secret
* [potctl describe service](potctl_describe_service.md): Get detailed information about a Service
* [potctl describe serviceaccount](potctl_describe_serviceaccount.md): Get detailed information about a ServiceAccount
* [potctl describe system-microservice](potctl_describe_system-microservice.md): Get detailed information about a System Microservice
* [potctl describe volume](potctl_describe_volume.md): Get detailed information about a Volume
* [potctl describe volume-mount](potctl_describe_volume-mount.md): Get detailed information about a Volume Mount

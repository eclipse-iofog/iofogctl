---
title: "iofogctl nats users create-mqtt-bearer"
description: "Create MQTT bearer NATS user. Usage, flags and examples of the iofogctl nats users create-mqtt-bearer command."
audience: operator
---

# iofogctl nats users create-mqtt-bearer

Create MQTT bearer NATS user

```text
iofogctl nats users create-mqtt-bearer APP_NAME USER_NAME [flags]
```

## Options

```text
      --expires-in int     Expiry in seconds
  -h, --help               help for create-mqtt-bearer
      --nats-rule string   NATS user rule name
      --output string      Output format: yaml|json|wide (default "yaml")
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl nats users](iofogctl_nats_users.md): NATS user operations

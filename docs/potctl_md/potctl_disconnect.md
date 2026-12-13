---
title: "potctl disconnect"
description: "Disconnect from a Control Plane. Usage, flags and examples of the potctl disconnect command."
audience: operator
---

# potctl disconnect

Disconnect from a Control Plane

## Synopsis

Disconnect from a Control Plane.

This will remove all client-side information for this Namespace. The Namespace will itself be deleted.
Use the connect command to reconnect after a disconnect.
If you would like to uninstall the Control Plane and/or Agents, use the delete command instead.

```text
potctl disconnect [flags]
```

## Examples

```bash
potctl disconnect -n NAMESPACE
```

## Options

```text
  -h, --help   help for disconnect
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads

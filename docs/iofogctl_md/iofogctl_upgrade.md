---
title: "iofogctl upgrade"
description: "Upgrade an Agent. Usage, flags and examples of the iofogctl upgrade command."
audience: operator
---

# iofogctl upgrade

Upgrade an Agent

## Synopsis

Schedule an upgrade of an Agent's node software.

Without --semver the Controller chooses the target version. With --semver the Agent upgrades to that version.

```text
iofogctl upgrade RESOURCE NAME [flags]
```

## Examples

```bash
iofogctl upgrade agent NAME
iofogctl upgrade agent NAME --semver v1.0.0
```

## Options

```text
  -h, --help            help for upgrade
      --semver string   Target fog node version (semver.org; optional leading v)
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl](iofogctl.md): Install, configure and operate control planes, edge nodes and workloads

---
title: "potctl upgrade"
description: "Upgrade an Agent. Usage, flags and examples of the potctl upgrade command."
audience: operator
---

# potctl upgrade

Upgrade an Agent

## Synopsis

Schedule an upgrade of an Agent's node software.

Without --semver the Controller chooses the target version. With --semver the Agent upgrades to that version.

```text
potctl upgrade RESOURCE NAME [flags]
```

## Examples

```bash
potctl upgrade agent NAME
potctl upgrade agent NAME --semver v1.0.0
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl](potctl.md): Install, configure and operate control planes, edge nodes and workloads

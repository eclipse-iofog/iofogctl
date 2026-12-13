---
title: "iofogctl rollback"
description: "Roll back an Agent. Usage, flags and examples of the iofogctl rollback command."
audience: operator
---

# iofogctl rollback

Roll back an Agent

## Synopsis

Schedule a rollback of an Agent's node software to an earlier version.

Without --semver the Controller chooses the target version. With --semver the Agent rolls back to that version.

```text
iofogctl rollback RESOURCE NAME [flags]
```

## Examples

```bash
iofogctl rollback agent NAME
iofogctl rollback agent NAME --semver v1.0.0
```

## Options

```text
  -h, --help            help for rollback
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

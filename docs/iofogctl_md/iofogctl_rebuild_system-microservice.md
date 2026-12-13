---
title: "iofogctl rebuild system-microservice"
description: "Rebuild a system microservice. Usage, flags and examples of the iofogctl rebuild system-microservice command."
audience: operator
---

# iofogctl rebuild system-microservice

Rebuild a system microservice

## Synopsis

Rebuild a system microservice.

```text
iofogctl rebuild system-microservice AppNAME/MsvcNAME [flags]
```

## Examples

```bash
iofogctl rebuild system-microservice AppNAME/MsvcNAME
```

## Options

```text
  -h, --help   help for system-microservice
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl rebuild](iofogctl_rebuild.md): Rebuild a microservice or system microservice

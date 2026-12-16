---
title: "iofogctl rebuild microservice"
description: "Rebuild a microservice. Usage, flags and examples of the iofogctl rebuild microservice command."
audience: operator
---

# iofogctl rebuild microservice

Rebuild a microservice

## Synopsis

Rebuild a microservice.

```text
iofogctl rebuild microservice AppNAME/MsvcNAME [flags]
```

## Examples

```bash
iofogctl rebuild microservice AppNAME/MsvcNAME
```

## Options

```text
  -h, --help   help for microservice
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl rebuild](iofogctl_rebuild.md): Rebuild a microservice or system microservice

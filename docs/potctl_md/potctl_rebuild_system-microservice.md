---
title: "potctl rebuild system-microservice"
description: "Rebuild a system microservice. Usage, flags and examples of the potctl rebuild system-microservice command."
audience: operator
---

# potctl rebuild system-microservice

Rebuild a system microservice

## Synopsis

Rebuild a system microservice.

```text
potctl rebuild system-microservice AppNAME/MsvcNAME [flags]
```

## Examples

```bash
potctl rebuild system-microservice AppNAME/MsvcNAME
```

## Options

```text
  -h, --help   help for system-microservice
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl rebuild](potctl_rebuild.md): Rebuild a microservice or system microservice

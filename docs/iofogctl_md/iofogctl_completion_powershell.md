---
title: "iofogctl completion powershell"
description: "Generate the autocompletion script for powershell. Usage, flags and examples of the iofogctl completion powershell command."
audience: operator
---

# iofogctl completion powershell

Generate the autocompletion script for powershell

## Synopsis

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	iofogctl completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.


```text
iofogctl completion powershell [flags]
```

## Options

```text
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions
```

## Options inherited from parent commands

```text
      --debug              Toggle for displaying verbose output of API clients (HTTP and SSH)
  -n, --namespace string   Namespace to execute respective command within (default "default")
  -v, --verbose            Toggle for displaying verbose output of iofogctl
```

## See also

* [iofogctl completion](iofogctl_completion.md): Generate the autocompletion script for the specified shell

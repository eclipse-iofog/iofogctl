---
title: "iofogctl completion fish"
description: "Generate the autocompletion script for fish. Usage, flags and examples of the iofogctl completion fish command."
audience: operator
---

# iofogctl completion fish

Generate the autocompletion script for fish

## Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	iofogctl completion fish | source

To load completions for every new session, execute once:

	iofogctl completion fish > ~/.config/fish/completions/iofogctl.fish

You will need to start a new shell for this setup to take effect.


```text
iofogctl completion fish [flags]
```

## Options

```text
  -h, --help              help for fish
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

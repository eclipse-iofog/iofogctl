---
title: "potctl completion fish"
description: "Generate the autocompletion script for fish. Usage, flags and examples of the potctl completion fish command."
audience: operator
---

# potctl completion fish

Generate the autocompletion script for fish

## Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	potctl completion fish | source

To load completions for every new session, execute once:

	potctl completion fish > ~/.config/fish/completions/potctl.fish

You will need to start a new shell for this setup to take effect.


```text
potctl completion fish [flags]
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
  -v, --verbose            Toggle for displaying verbose output of potctl
```

## See also

* [potctl completion](potctl_completion.md): Generate the autocompletion script for the specified shell

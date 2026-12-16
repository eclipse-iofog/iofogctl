---
title: "iofogctl completion zsh"
description: "Generate the autocompletion script for zsh. Usage, flags and examples of the iofogctl completion zsh command."
audience: operator
---

# iofogctl completion zsh

Generate the autocompletion script for zsh

## Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(iofogctl completion zsh)

To load completions for every new session, execute once:

#### Linux:

	iofogctl completion zsh > "${fpath[1]}/_iofogctl"

#### macOS:

	iofogctl completion zsh > $(brew --prefix)/share/zsh/site-functions/_iofogctl

You will need to start a new shell for this setup to take effect.


```text
iofogctl completion zsh [flags]
```

## Options

```text
  -h, --help              help for zsh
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

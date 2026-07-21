## utilitas completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(utilitas completion zsh)

To load completions for every new session, execute once:

#### Linux:

	utilitas completion zsh > "${fpath[1]}/_utilitas"

#### macOS:

	utilitas completion zsh > $(brew --prefix)/share/zsh/site-functions/_utilitas

You will need to start a new shell for this setup to take effect.


```
utilitas completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas completion](utilitas_completion.md)	 - Generate the autocompletion script for the specified shell


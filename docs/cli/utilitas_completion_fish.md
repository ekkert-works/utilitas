## utilitas completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	utilitas completion fish | source

To load completions for every new session, execute once:

	utilitas completion fish > ~/.config/fish/completions/utilitas.fish

You will need to start a new shell for this setup to take effect.


```
utilitas completion fish [flags]
```

### Options

```
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas completion](utilitas_completion.md)	 - Generate the autocompletion script for the specified shell


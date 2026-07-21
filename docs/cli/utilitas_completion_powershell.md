## utilitas completion powershell

Generate the autocompletion script for powershell

### Synopsis

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	utilitas completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.


```
utilitas completion powershell [flags]
```

### Options

```
  -h, --help              help for powershell
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas completion](utilitas_completion.md)	 - Generate the autocompletion script for the specified shell


## utilitas completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(utilitas completion bash)

To load completions for every new session, execute once:

#### Linux:

	utilitas completion bash > /etc/bash_completion.d/utilitas

#### macOS:

	utilitas completion bash > $(brew --prefix)/etc/bash_completion.d/utilitas

You will need to start a new shell for this setup to take effect.


```
utilitas completion bash
```

### Options

```
  -h, --help              help for bash
      --no-descriptions   disable completion descriptions
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas completion](utilitas_completion.md)	 - Generate the autocompletion script for the specified shell


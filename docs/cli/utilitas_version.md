## utilitas version

Print the planned version changes from conventional commits

```
utilitas version [flags]
```

### Options

```
      --base string            base branch to compare against (default: the repository's main or master)
  -h, --help                   help for version
      --include-unconfigured   include projects without a utilitas.yaml
      --json                   emit JSON
      --write                  write the computed version back to each released project's utilitas.yaml
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas](utilitas.md)	 - Monorepo management tool


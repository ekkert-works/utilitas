## utilitas affected

List projects affected by changes since the base branch

```
utilitas affected [flags]
```

### Options

```
      --base string            base branch to compare against (default: the repository's main or master)
      --committed              scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree
      --files strings          use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)
  -h, --help                   help for affected
      --include-unconfigured   include projects without a utilitas.yaml
      --json                   emit JSON
      --staged                 scope to changes staged in the index (compared against HEAD)
      --to string              compare up to this ref instead of the working tree (a commit-to-commit diff)
      --uncommitted            scope to uncommitted changes in the working tree (compared against HEAD)
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas](utilitas.md)	 - Monorepo management tool


## utilitas run

Run a task across affected projects with caching and parallelism

```
utilitas run <task> [flags]
```

### Options

```
      --base string            base branch to compare against (default: the repository's main or master)
      --committed              scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree
      --continue               keep running a project's task even when a dependency's task failed, instead of skipping it
      --files strings          use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)
  -h, --help                   help for run
      --include-unconfigured   include projects without a utilitas.yaml
      --jobs int               max concurrent tasks (default 11)
      --json                   emit JSON
      --no-cache               disable the cache for this run: every task runs and no result is stored
      --staged                 scope to changes staged in the index (compared against HEAD)
      --timeout duration       per-task timeout, for example 30s or 5m (0 disables it)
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


## utilitas release

Release affected projects: bump versions, write changelogs, commit, and tag

```
utilitas release [flags]
```

### Options

```
      --base string            base branch to compare against (default: the repository's main or master)
  -h, --help                   help for release
      --include-unconfigured   include projects without a utilitas.yaml
      --push                   push the release commit and tags to origin (requires --write)
      --write                  apply the release: write versions and changelogs, commit, and tag
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas](utilitas.md)	 - Monorepo management tool


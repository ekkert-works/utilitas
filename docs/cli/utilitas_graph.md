## utilitas graph

Print the dependency graph as Graphviz DOT

```
utilitas graph [flags]
```

### Options

```
      --format string          output format: dot, json, or tree (default "dot")
  -h, --help                   help for graph
      --include-unconfigured   include projects without a utilitas.yaml
```

### Options inherited from parent commands

```
      --log-level string   telemetry log level on stderr: debug, info, warn, error (default "warn")
      --root string        workspace root directory (default ".")
```

### SEE ALSO

* [utilitas](utilitas.md)	 - Monorepo management tool
* [utilitas graph show](utilitas_graph_show.md)	 - Show a single project's facts and dependency relationships
* [utilitas graph why](utilitas_graph_why.md)	 - Show the dependency path from one project to another


# utilitas

A monorepo management tool for an arbitrary collection of projects in various
programming languages. The focus is speed and correctness, and tracking the true
ownership of each project.

This document describes the design for a proof of concept and the ordered list of
behaviors it will deliver.

## What it does

`utilitas` is a Go CLI that manages a collection of projects living in one
repository. It discovers the projects, models the dependencies between them,
works out which projects a change affects, runs tasks across them with caching and
parallelism, computes versions from conventional commits, and resolves ownership.

## Design

The tool follows hexagonal (ports and adapters) architecture. The domain is
framework-free and pure: the project model, the dependency graph, affected-project
computation, version-bump computation, cache-key computation, and ownership
matching are all pure functions over data. Adapters sit at the edges: the
filesystem, git, the command runner, the cache store, and the CLI. Ports connect
them, and architecture tests enforce the boundaries.

### Discovery

Projects are auto-detected by convention from native manifests:

- Go: `go.mod`
- Node.js: `package.json`
- Python: `pyproject.toml`

An optional per-project `utilitas.yaml` overrides the discovered name and augments
the project with extra fields (tasks, explicit dependencies, version).

### Dependency graph

Dependencies are inferred from native manifests within a single ecosystem (a
`go.mod` require that resolves to another in-repo Go module, a `package.json`
dependency whose name matches an in-repo Node project, and so on). Explicit
`depends_on` entries in `utilitas.yaml` augment and override the inferred edges.
Cross-language edges are expressed only through `depends_on`, because a Go module
cannot infer a Python dependency. A dependency cycle is reported as an error.

The graph is visualized as Graphviz DOT, which can be piped to `dot` for SVG or
PNG output.

### Affected detection

A project is affected when its own files changed, or when a transitive upstream
dependency is affected. The default comparison base is the merge-base with the
base branch. A `--since <ref>` flag overrides the base.

### Tasks

Each language has default task commands (for example `go build` and `go test` for
Go), which a project's config can override. Tasks run in topological order over
the dependency graph, and independent projects run in parallel under a bounded
concurrency limit. A task that fails causes its dependents to be skipped, and the
failure is reported.

### Caching

Each project and task has a cache key computed from the hash of the project's
files, the task command, and the cache keys of its upstream dependencies. The
cache stores the exit code and captured output. On a cache hit the task is skipped
and its output is replayed. A change to an upstream project invalidates the cache
keys of its dependents, which keeps the cache transitively correct.

### Versioning

The repository uses a single-version policy: in-repo dependencies are referenced
by name and always build against the current source, so there is no internal
version pinning to manage. A version number exists for publishing a project to
consumers outside the repository, and it is stored as a `version` field in each
project's config.

Versions are computed from conventional commits. Each affected project's bump
level is derived from the commits that touch it (feat gives minor, fix gives
patch, a breaking change gives major). A dependent mirrors the highest upstream
bump level applied to it.

### Ownership

Ownership is resolved from a root `CODEOWNERS` file using path globs with
last-match-wins semantics, matching GitHub CODEOWNERS behavior.

### Output

Data commands print human-readable text by default and machine-readable JSON with
`--json`.

## Defaults

These are reversible choices for the proof of concept:

- Per-project config file: `utilitas.yaml`.
- Dependencies: `cobra` for the CLI, `gopkg.in/yaml.v3` for config parsing. Git
  runs by shelling out to the `git` binary. Conventional-commit parsing is
  hand-rolled.
- Cache location: `.utilitas/cache/`.

## Planned behaviors

The proof of concept is built test-first, one behavior per cycle, ordered by
capability. Each capability ends with a CLI command, so the tool is usable after
every group.

### A. Discovery

1. Discovers a Go project from a directory containing `go.mod` (name from module
   path, language Go, root path).
2. Walks a tree and discovers multiple projects across Go, Node, and Python
   manifests.
3. A directory with no manifest and no config is not treated as a project.
4. An optional `utilitas.yaml` overrides the discovered name and adds fields.
5. `utilitas list` prints discovered projects; `--json` emits JSON.

### B. Dependency graph

6. Infers Go edges from `go.mod` requires that resolve to in-repo projects.
7. Infers Node and Python edges from manifest dependencies matching in-repo
   project names.
8. Explicit `depends_on` augments and overrides inferred edges.
9. A dependency cycle is detected and returned as an error.
10. `utilitas graph` emits Graphviz DOT; `--json` emits nodes and edges.

### C. Affected detection

11. Maps a changed file to its owning project (nearest enclosing project root).
12. A project with changed files is affected.
13. Affected propagates to transitive dependents through the graph.
14. The git adapter computes changed files from merge-base(base, HEAD) to the
    working tree; `--since` overrides the base.
15. `utilitas affected` prints affected projects; `--json` emits JSON.

### D. Task running, parallelism, caching

16. Resolves a task command: language default, overridden by config.
17. Runs a single project's task via the command runner, capturing exit code and
    output.
18. Runs a task across affected projects in topological order.
19. Independent projects' tasks run in parallel under a bounded concurrency limit.
20. Computes a project and task cache key from file hashes, command, and upstream
    cache keys.
21. A cache hit skips execution and replays stored output.
22. A change to an upstream project invalidates a downstream project's cache key.
23. A failed task skips its dependents and is reported.
24. `utilitas run <task>` runs across affected projects with caching and
    parallelism, prints a summary, and supports `--json`.

### E. Versioning

25. Parses a conventional commit subject into a bump level (feat to minor, fix to
    patch, breaking to major, otherwise none).
26. Computes a project's bump from its attributed commits in the range (highest
    precedence wins).
27. Increments a semver version by a bump level.
28. Cascade: a dependent mirrors the highest upstream bump level applied to it.
29. `utilitas version` prints the version plan (project: current to next) and
    supports `--json`.

### F. Ownership

30. Parses a `CODEOWNERS` file into ordered (glob, owners) rules.
31. Resolves owners for a path with last-match-wins semantics.
32. `utilitas owners <path>` prints the resolved owners and supports `--json`.

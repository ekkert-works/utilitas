# AGENTS.md

This file provides guidance to AI agents when working with code in this repository.

## What this is

`utilitas` is a monorepo management tool written in Go. It discovers projects across
languages (Go, Node.js, Python), models the dependency graph between them, computes which
projects a change affects, runs tasks across them with caching and parallelism, computes
versions from conventional commits, and resolves ownership from CODEOWNERS. The README
documents the user-facing commands; this file covers building, testing, and the internal
architecture.

## Commands

```sh
go build -o utilitas ./cmd/utilitas   # build the binary
go build ./...                        # compile everything
go test ./...                         # run all tests
go vet ./...                          # static checks
go test ./internal/task/              # test a single package
go test ./internal/task/ -run TestRun # run tests matching a name
go test -race ./...                   # run with the race detector
```

There is no Makefile or task runner config; the `go` toolchain is the build interface. Go
version is pinned in `go.mod` (currently 1.26.4).

## Architecture

The codebase follows hexagonal (ports and adapters) architecture. The boundary is enforced
by a test, not by convention alone.

### Layout

- `cmd/utilitas/main.go` is the entry point. It calls `cli.NewRootCommand().Execute()`.
- `internal/cli/` is the inbound adapter. Each command builds itself in its own file and
  registers a factory from an `init` function (see `registry.go`); `root.go` binds the
  persistent flags into the `app` composition root and adds every registered command. The
  `app` (`app.go`) constructs the concrete adapters and reads the real filesystem, so no
  adapter literal appears in a command file. Each command's `RunE` reads flags, calls a use
  case, then formats the result through a `RunX` presenter (for example `RunRun`,
  `RunVersion`) defined in the command's file.
- Each user-facing operation is a vertical slice: one package under `internal/` that holds its
  framework-free use case, the narrow ports it consumes, and its tests. The slices are `run`,
  `affectedprojects`, `check`, `planpublish`, `planonboarding`, `prunecache`, `resolveowners`,
  `graphdetail` (the `graph`, `graph show`, and `graph why` queries), and `release` (the
  `version`, `changelog`, `tag`, and `release` operations, which share a planning core and the
  `CommitSource` and `ReleaseEffects` ports). Each composes the domain packages and returns a
  structured result; the CLI formats that result and emits telemetry. There is no shared
  use-case layer. Selecting the workspace's managed projects is a domain concern,
  `project.Managed`, that the slices and the `list` command call directly. See `docs/adr/0028`.
- `internal/adapters/` holds the outbound adapters: `git` (shells out to `git`), `shell`
  (the command `Runner`), `cache` (the on-disk `CacheStore`), `npm` (the npm `Publisher`), and
  `pypi` (the PyPI `Publisher`).
- The shared domain packages are `project`, `graph`, `affected`, `version`, `task`, `owners`,
  `onboarding`, `publish`, `constraints`, and `glob`. These are pure and framework-free, and a
  slice imports the ones it needs. `bootstrap` is a domain package that holds the scaffold
  planning (`PlanRepo`, `PlanApp`); the `bootstrap` command calls it directly, so it needs no
  separate slice.
- `internal/architecture/boundary_test.go` walks the domain and slice packages and fails the
  build if any of them imports an adapter, the CLI, or cobra/pflag. When adding a package under
  `internal/`, it is treated as domain unless its top directory is listed in `adapterPackages`
  in that test.

### How the layers connect

Domain code never touches the real filesystem, git, or the shell directly. Instead:

- The filesystem is a port: domain functions take an `fs.FS`. `root.go` passes `os.DirFS(root)`;
  tests pass `fstest.MapFS`.
- Command execution is the `task.Runner` port (`Run(ctx, workdir, command) (Result, error)`),
  implemented by `shell.Runner`. A command that runs and exits non-zero is a `Result` with a
  non-zero `ExitCode`, not a Go error; an error means the command could not be executed at all.
  Cancelling the context stops the command and its child processes; the CLI derives that
  context from `signal.NotifyContext` so an interrupt cancels an in-flight run.
- Caching is the `task.CacheStore` port, implemented by `internal/adapters/cache`. The cache is
  bounded by the root config's `cache` limits: `PruneCache` reads them and applies them through the
  `CachePruner` port, wired in `app.go` to the adapter's `Prune`, which evicts entries past the TTL
  and then the least-recently-used entries over the size limit. `Get` touches an entry's mtime on a
  hit so eviction is truly least-recently-used. `run` cleans the cache automatically:
  `StartCacheCleanup` launches the prune in a goroutine that overlaps task execution and is joined
  after the summary prints, so it never adds latency the user waits on; a prune error is logged and
  never fails the run. The `cache prune` command runs the same eviction on demand. With no `cache`
  config, `PruneCache` returns early and nothing is evicted. See `docs/adr/0022`.
- Git is called only from the CLI adapter through the `git` adapter. For the affected and run
  commands, the edge helper in `changesource.go` turns changed files into a plain list before any
  use case sees them. The release commands (version, tag, changelog, release) instead read git
  through the `CommitSource` port injected into the use case: it supplies the commits in a range
  and the most recent release and per-project tags, and the use case reads the versioning mode and
  resolves its own commit ranges from it. This mirrors `ReleaseEffects`, the write-side port for a
  release (tag, commit, push). The `app` composition root wires both ports to the real git adapter
  (see `commitSource` and `releaseEffects` in `app.go`), so git stays at the edge while the use
  case stays framework-free.
- Telemetry stays at the edge. `task.Run` measures each project's duration and reports
  progress through optional `Start func(project.Project)` and `Report func(ProjectResult)`
  callbacks; neither the domain nor a use case imports `slog`. The `run` use case forwards the
  `Start`/`Report`/`Stream` seams so the CLI can wire logging and live streaming into them.
  Each `RunX` presenter takes a `*slog.Logger` and logs a one-line summary of what it did;
  `RunRun` also logs the start and finish of each task and a run summary with the cache
  hit-rate. The level is the global `--log-level` flag, and logs go to stderr while data goes
  to stdout.

When adding a command, follow the existing shape: create a new slice package under `internal/`
holding a framework-free function that takes `fs.FS` and the narrow ports it consumes and returns
a structured result; add the command's file under `internal/cli/` with an `init` that registers
its factory, draw any adapters it needs from the `app` composition root, and format the result in
a `RunX` presenter. The boundary test keeps the slice framework-free, and it stays testable
without real I/O.

## Domain model and correctness constraints

- A project is any directory containing a recognized manifest (`go.mod`, `package.json`,
  `pyproject.toml`, `pom.xml`, `build.gradle`, or `build.gradle.kts`). Identity and
  same-ecosystem dependencies come from the manifest. Maven and Gradle are separate
  `Language` values (`maven`, `gradle`), each with its own identity and default commands.
  A Maven project's identity is `groupId:artifactId`, with `groupId` inherited from `<parent>`
  when absent. A Gradle module records no name of its own, so its identity is the directory
  base name, overridden by the Gradle project path from `settings.gradle`
  (`include` and `rootProject.name`); its in-repo dependencies are `project(':name')`
  references (see `parseGradle` and `newGradleScope` in `internal/project/discover.go`). An
  optional `utilitas.yaml` overrides the name and adds `version`, `depends_on` (the only way
  to express cross-language edges), and per-task command overrides. `Project.ManifestName` is
  the ecosystem identity used for dependency resolution and is kept stable even when `Name` is
  overridden. Discovery skips paths matched by `.gitignore` files, root and nested, each
  governing its own subtree (see `internal/project/ignore.go`); the matcher covers component
  names, directory-only and anchored patterns, leading `**/` and trailing `/**`, per-segment
  globs, and negation (`!`) with last-match-wins. A mid-pattern `**` matches a single segment
  only.
- Affected detection: a project is affected when its own files changed or when a project it
  transitively depends on is affected. Changed files come from the git diff between the
  merge-base of the base ref and HEAD plus the working tree. A changed file matching one of
  the workspace's `global_dependencies` globs (top-level in the root `utilitas.yaml`, read by
  `project.ReadGlobalDependencies` and matched by `internal/affected/glob.go`) marks every
  managed project affected, bypassing the graph. This applies to the `affected` and `run`
  commands only; versioning is unaffected. See `docs/adr/0011`.
- Run scope: `run` filters to the affected set only when a change-scope flag is given (`--base`,
  `--to`, `--committed`, `--staged`, `--uncommitted`, `--files`). With no such flag it runs
  every managed project and lets the cache replay the unchanged ones; the CLI decides this in
  `run.go` via `scopeRequested`, and the use case skips affected detection when
  `RunInput.AllProjects` is set. The `affected` command always uses the diff-based set. See
  `docs/adr/0025`.
- Cache keys are transitive: a project's key hashes its files, its resolved command, and the
  keys of its dependencies, so any upstream change invalidates downstream keys. This is what
  keeps the cache correct across the graph. See `docs/adr/0002`.
- Versions follow a single-version policy: in-repo dependencies are referenced by name and
  always build against current source, so there is no internal version pinning. A `version` in
  `utilitas.yaml` exists only for publishing outside the repo. See `docs/adr/0001`.

When a change touches affected detection, cache-key computation, or version cascade, treat
correctness as the priority over speed and cover the transitive behavior in tests.

## Conventions

- Architecture decisions are recorded as ADRs in `docs/adr/`, numbered and in MADR format.
  Add one when making a decision a future reader would need the reasoning for.
- Commit messages follow conventional commits (`feat:`, `fix:`, `test:`, `docs:`, with
  scopes like `feat(cli):`). The `version` command parses these, so the format is load-bearing.
- Always assert through `stretchr/testify`; do not use the standard library's `t.Errorf` or
  `t.Fatalf` for assertions. Use `require.*` where a failure should stop the test, `assert.*`
  where it should continue, and `Equal` for value and slice comparison. Benchmarks keep
  `b.Fatal` inside the measured loop. See `docs/adr/0023`.
- The command runner uses `sh -c`, so the tool is POSIX-only.

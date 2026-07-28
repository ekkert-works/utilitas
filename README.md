# utilitas

A monorepo management tool for an arbitrary collection of projects in various
programming languages. The focus is speed and correctness, and tracking the true
ownership of each project.

`utilitas` discovers the projects in a repository, models the dependencies between
them, works out which projects a change affects, runs tasks across them with caching
and parallelism, computes versions from conventional commits, and resolves ownership
from a CODEOWNERS file.

This is a proof of concept. See the [Limitations](#limitations) section for the
boundaries of what it currently does.

## Build

```sh
go build -o utilitas ./cmd/utilitas
```

This produces a `utilitas` binary. The examples below assume it is on your PATH.

Every command accepts a `--root` flag (default `.`) that points at the workspace
root, and data commands accept `--json` for machine-readable output. The
project-oriented commands manage only opted-in projects by default and accept
`--include-unconfigured` to include every discovered project; see [Opt-in projects](#opt-in-projects).

## Commands

### bootstrap

Scaffolds a new Go monorepo, or a new application within one, in the hexagonal
layout utilitas expects. It never overwrites an existing file, and `--dry-run`
previews the plan on either subcommand.

`bootstrap repo <name>` writes the workspace root into a new `<name>/` directory:

```sh
utilitas bootstrap repo demo
utilitas bootstrap repo demo --dry-run
```

```
  create  go workspace (demo/go.work)
  create  workspace config (demo/utilitas.yaml)
  create  ignore the cache directory (demo/.gitignore)
  create  readme (demo/README.md)
```

`bootstrap app <name>` scaffolds one application as its own Go module and
registers it in the root `go.work`. Run it from the repository root:

```sh
utilitas bootstrap app payments
utilitas bootstrap app my-service                  # a hyphenated name is allowed
utilitas bootstrap app payments --module example.com/team
```

```
  create  go module (payments/go.mod)
  create  entry point (payments/cmd/payments/main.go)
  create  example slice (payments/internal/greet/greet.go)
  create  example slice test (payments/internal/greet/greet_test.go)
  create  adapters package (payments/internal/adapters/adapters.go)
  create  boundary test (payments/internal/architecture/boundary_test.go)
  create  project config (payments/utilitas.yaml)
  create  register payments in go.work (go.work)
```

The application is organized by vertical slice. Each slice is a package under
`internal/` holding one operation's use case and the narrow ports it consumes;
there is no shared use-cases layer above the slices. The scaffold ships one
example slice, `internal/greet`, with a passing test that drives it through a
fake port. Outbound adapters sit in `internal/adapters` and implement the
slices' ports; `cmd/<name>/main.go` is the composition root that wires an adapter
into the slice. An architecture test (`internal/architecture/boundary_test.go`)
fails the build if a slice imports an adapter. It builds and tests with no
third-party dependencies.

The module path is `<prefix>/<name>`. The prefix comes from the repository's
`origin` git remote (`git@github.com:org/repo.git` and
`https://github.com/org/repo` both give `github.com/org/repo`); `--module` sets
the prefix explicitly, which is needed when there is no remote yet. A hyphenated
name keeps the hyphen in the directory, module path, and binary (`my-service`
stays `my-service`); the slice keeps its own fixed package name either way.

Re-running either subcommand reports each already-present file as `skip`, and
`bootstrap app` reports an already-registered `go.work` entry as `skip` too.

### onboarding

Sets up the workspace for utilitas and shows example commands. Run this first.
It is automatic and idempotent: it reports prerequisites (git availability and
the detected base branch), then applies a few safe setup steps, never overwriting
existing files.

```sh
utilitas onboarding            # apply the setup
utilitas onboarding --dry-run  # preview the steps without writing
```

The setup steps are:

- add `.utilitas/` to `.gitignore` so the task cache is not committed,
- create a starter `CODEOWNERS` when none exists,
- scaffold a `utilitas.yaml` (name, starting version, default tasks) into each
  discovered project that lacks one.

```
Setup:
  create  ignore the .utilitas/ cache directory (.gitignore)
  create  create a starter CODEOWNERS (CODEOWNERS)
  create  scaffold utilitas.yaml for example.com/api (api/utilitas.yaml)

Try:
  utilitas list
  utilitas run test
  ...
```

Re-running it reports each already-satisfied step as `skip`.

### list

Lists the projects utilitas manages: the ones that declare a `utilitas.yaml`. Pass
`--include-unconfigured` to list every discovered project instead. See [Opt-in projects](#opt-in-projects).

```sh
utilitas list
utilitas list --include-unconfigured
```

```
NAME             LANGUAGE  ROOT
example.com/api  go        services/api
example.com/db   go        services/db
@org/web         node      web
```

### graph

Prints the dependency graph. The default format is Graphviz DOT; `--format` selects
`dot`, `json`, or `tree`.

```sh
utilitas graph
utilitas graph | dot -Tsvg -o graph.svg
utilitas graph --format=tree
```

DOT is the default and renders to an image through `dot`:

```
digraph utilitas {
  "example.com/api" -> "example.com/db";
  "example.com/db";
  "@org/web";
}
```

`--format=tree` prints an indented ASCII tree, rooted at the projects nothing depends
on and descending into each project's dependencies. A project reached by more than one
path is expanded on each path:

```
web
├── api
│   └── db
└── worker
    └── db
```

`--format=json` emits `{ "nodes": [...], "edges": [{"from": ..., "to": ...}] }`. The
older `--json` flag is a deprecated alias for `--format=json`.

#### graph show

Prints one project's facts and its dependency relationships: language, root, the
commands that run its tasks, and its direct and transitive dependencies and
dependents.

```sh
utilitas graph show api
utilitas graph show api --format=json
```

```
api
language: go
root: services/api
tasks:
  build: go build ./...
  test: go test ./...
dependencies: db
transitive dependencies: db, util
dependents: web
transitive dependents: frontend, web
```

#### graph why

Prints the shortest dependency path from one project to another, explaining why the
first depends on the second. When there is no such path it says so, and notes when the
reverse dependency holds instead.

```sh
utilitas graph why frontend db   # frontend -> web -> api -> db
utilitas graph why db frontend   # no dependency path from db to frontend; frontend depends on db
utilitas graph why frontend db --format=json
```

Both subcommands default to the opted-in projects and take `--include-unconfigured` to
consider every discovered project, and `--format` to select `text` (default) or `json`.

### affected

Lists the projects affected by the changes on the current branch: those whose own
files changed, plus every project that transitively depends on them. A change to a
file matched by the workspace's [global dependencies](#global-dependencies) marks
every project affected.

```sh
utilitas affected
utilitas affected --base develop
utilitas affected --base HEAD~3
utilitas affected --base origin/main --to "$SHA"
utilitas affected --committed
utilitas affected --staged
utilitas affected --files api/main.go,db/schema.sql
git diff --name-only main | utilitas affected --files -
```

The comparison base is the merge-base with `--base`, which takes any git ref (a
branch, tag, or commit) and defaults to `main`. The tip defaults to the working tree,
so committed branch changes and uncommitted edits both count. `--to` sets the tip
to an explicit commit for a commit-to-commit diff, which lets CI compare two
arbitrary commits such as `origin/main` and `$SHA` with no working tree involved.

`--committed`, `--staged`, and `--uncommitted` scope the diff instead. `--committed`
compares the merge-base against HEAD, so only committed branch changes count and the
working tree is ignored. `--staged` diffs the index against HEAD (staged changes).
`--uncommitted` diffs the working tree against HEAD (staged and unstaged edits). The
three compare against HEAD or the index rather than the base, so they ignore `--base`
and `--to`, and only one may be given at a time. Like the default diff, they
exclude untracked files.

`--files` bypasses git and takes the changed files from the caller, for editor
integrations or CI that already computed the diff. Repeat the flag or comma-separate the
paths, or pass `-` to read newline-separated paths from stdin. It cannot be combined with
`--base`, `--to`, or the scope flags.

### run

Runs a task across the workspace, in dependency-first order, with caching and
parallelism. By default it runs every managed project and lets the cache decide:
a project whose files, command, and dependencies are unchanged since its last run
is replayed from the cache, and the rest run from scratch. Passing a change-scope
flag narrows the run to the projects affected by that change set. See
[ADR 0025](docs/adr/0025-run-defaults-to-all-projects-and-scopes-on-request.md).

```sh
utilitas run test                # every managed project; cache replays unchanged
utilitas run build --jobs 4
utilitas run test --base main    # only projects the branch changed vs main
```

```
PROJECT          STATUS  EXIT
example.com/api  ok      0
example.com/db   ok      0
```

A project's status is `ok` (ran successfully), `cached` (replayed from the cache),
`failed` (ran and exited non-zero), `skipped` (a dependency failed, so it did not
run), `n/a` (the project does not define this task, so there was nothing to run),
or `error` (the command could not be executed). The output of each failed
task is printed below the table so a failure can be diagnosed without re-running
it. The command exits non-zero when any project is `failed`, `skipped`, or
`error`, so it can gate a CI pipeline. An `n/a` project is not a failure: a task
that no project defines runs nothing and exits zero.
On an interrupt (Ctrl-C or `SIGTERM`), the run stops the in-flight tasks and the
child processes they started, then reports the partial result.
`--jobs` sets the maximum number of concurrent tasks (default: the number of CPUs).
`--timeout` bounds how long each task may run, for example `--timeout 30s` or
`--timeout 5m`; a task that exceeds it is stopped and reported as `failed` (the
default, `0`, disables the timeout).
`--continue` keeps a project's task running when a dependency's task failed. By
default such a dependent is `skipped`, and the skip cascades down the chain; with
`--continue` the dependent runs instead. Dependencies still run first, so ordering
holds, and the flag lifts only the skip. The command still exits non-zero when any
task failed, so a failure is never hidden. Use it to see every project's result in a
single run, for example when checking tests or lint across the workspace.
`--no-cache` disables the cache for the whole run: every task runs and no result is
stored. Use it to force a clean run or to check a suspected stale replay. To keep
caching for most tasks while forcing one to always run, mark it with `always_run` in
`utilitas.yaml` instead (see [Project configuration](#project-configuration)).
`--base`, `--to`, `--files`, and the `--committed`, `--staged`, and
`--uncommitted` scope flags narrow the run to the projects affected by that change
set, computed as they are for `affected`. With none of them set, the run covers
every managed project. An empty run set, from a scope flag that matches no project
or a workspace with no managed projects, prints `No projects to run.`
`--include-unconfigured` includes projects without a `utilitas.yaml`. By default the run manages
only opted-in projects, so unconfigured directories (the workspace root, a Maven
module, a dependency-only package) are neither hashed nor run. See
[Opt-in projects](#opt-in-projects).

`--log-level` (default `warn`) is a global flag that controls structured telemetry
on stderr, separate from the data on stdout. At `info` every command emits a
one-line summary of what it did and how long it took. `run` emits more: a line as
each task starts, a line as each finishes (status, whether it was cached, exit
code, and duration), and a final summary with the totals, cache hit-rate, and the
run's wall-clock time:

```sh
utilitas run build --log-level info
```

```
level=INFO msg="task started" task=build project=example.com/api
level=INFO msg="task finished" task=build project=example.com/db status=cached cached=true exitCode=0 durationMs=4
level=INFO msg="run finished" task=build total=2 ran=0 cached=2 skipped=0 notask=0 failed=0 cacheHitPct=100 durationMs=11
```

### version

Prints the planned version changes computed from conventional commits in the range.
A `feat` is a minor bump, a `fix` is a patch, and a `!` before the colon or a
`BREAKING CHANGE:` footer in the commit body is a major. A bump cascades to dependents.

```sh
utilitas version
```

```
PROJECT          BUMP   CURRENT  NEXT
example.com/api  patch  2.1.0    2.1.1
example.com/db   patch  1.4.0    1.4.1
```

Projects with no effective bump are omitted. By default the range runs from the
most recent release tag reachable from HEAD to HEAD, or spans the full history
when the repository has no tags, so running on the base branch reports the release
the current commits imply. `--base` overrides the range.

By default the command only prints the plan. Pass `--write` to persist each
released project's `NEXT` version back into its `utilitas.yaml`, updating the
`version` field in place and leaving comments, key order, and other fields
untouched:

```sh
utilitas version --write
```

Only opted-in projects (those that already declare a `utilitas.yaml`) are
rewritten, so `--write` never creates a config file for a project that has none,
even under `--include-unconfigured`. For a Node project the same version is also
written into its `package.json`, and for a Python project into its
`pyproject.toml`, so the version npm or PyPI publishes stays in step with the
config.

### changelog

Writes a `CHANGELOG.md` into each released project's directory, from the same
conventional commits `version` uses. Each new release section is prepended above
the existing content under a single `# Changelog` title.

```sh
utilitas changelog
```

Commits are grouped by type: breaking changes (a `!` before the colon or a
`BREAKING CHANGE:` footer) under Breaking Changes first, `feat` under Features, `fix`
under Bug Fixes, `perf` under Performance, and every other recognized type under Other.
A breaking commit also appears under its type section; its Breaking Changes entry shows
the footer text, or the commit description when it carries only the `!` marker. A
commit's scope is shown inline (`**scope:** description`). A project released only
because a dependency was bumped gets a dependency-updates note. Non-conventional commits
(such as merge commits) are skipped, and only released projects get a file. Like
`version`, the range defaults to the commits since the most recent release tag, or
the full history when the repository has no tags. `--base` overrides it.

### tag

Creates an annotated git tag for each project the version plan marks as released,
from the same conventional commits `version` uses. Each tag is named
`<name>@<version>` (for example `example.com/api@1.1.0`) and carries a
`Release <name> <version>` message.

```sh
utilitas tag
```

```
created example.com/api@1.1.0
```

Tags are created locally only; pushing them is left to you. A name that already
exists is an error rather than being overwritten. Projects with no effective bump
get no tag. Like `version`, the range defaults to the commits since the most recent
release tag, or the full history when the repository has no tags. `--base`
overrides it.

### release

Runs the whole release from one command. It computes the version plan once and
drives every output from it: it writes each released project's next version into
its `utilitas.yaml` (and, for a Node project, its `package.json`), prepends a
`CHANGELOG.md` section, records one release commit, and creates a tag per released
project on that commit. Doing all of it from a
single plan avoids the double bump that running `version --write`, `changelog`, and
`tag` separately can produce, since each of those recomputes the plan from the
already-rewritten `utilitas.yaml`.

By default it previews and changes nothing, printing the plan and the actions it
would take:

```sh
utilitas release
```

```
PROJECT          BUMP   CURRENT  NEXT
example.com/api  minor  1.0.0    1.1.0

Would write:
  api/utilitas.yaml
  api/CHANGELOG.md
Would commit: chore(release): example.com/api@1.1.0
Would tag:
  example.com/api@1.1.0
```

Pass `--write` to apply it. The steps run in order: write versions, write
changelogs, commit, then tag. The commit stages only the files the release wrote
and carries a `chore(release):` subject, which never triggers a bump. A single
released project becomes the subject (`chore(release): example.com/api@1.1.0`);
several are summarized by count with each release listed in the body. Before the
first write, the command checks that no target tag already exists and aborts
without changing anything if one does, so a release is all-or-nothing.

```sh
utilitas release --write
```

```
wrote api/utilitas.yaml
wrote api/CHANGELOG.md
committed chore(release): example.com/api@1.1.0
created example.com/api@1.1.0
```

Pass `--push` (which requires `--write`) to push the release commit and its tags to
`origin` after tagging:

```sh
utilitas release --write --push
```

When the plan is empty the command prints `nothing to release` and makes no commit.
`--base` overrides the commit range as it does for the other release commands, and
`--include-unconfigured` includes projects without a `utilitas.yaml`.

### publish

Publishes released projects to their package registries. It reads the version
recorded in each project's manifest and publishes that, so run it after a release
has set the versions. By default it previews and publishes nothing:

```sh
utilitas publish
```

```
would publish @org/web@1.1.0 to npm
would publish svc@3.0.0 to PyPI
example.com/api is published via its tag
```

Pass `--write` to publish:

```sh
utilitas publish --write
```

```
published @org/web@1.1.0
published svc@3.0.0
example.com/api published via tag
```

A Node project is published by running `npm publish` in its directory;
authentication comes from npm's own configuration (`.npmrc`, `NPM_TOKEN`). A Python
project is published by building a distribution (`python -m build`) and uploading
it (`twine upload`); authentication comes from twine's own configuration
(`~/.pypirc`, `TWINE_*`). Before publishing, the version in `package.json` or
`pyproject.toml` is checked against any `version` in the project's `utilitas.yaml`,
and a mismatch aborts the run before anything is uploaded. A Go module is already
published by the tag `release --push` sends, so it is reported as published via its
tag and nothing is uploaded.

A version already on the registry is not re-published: the registry rejects the
duplicate and the command surfaces that error. `--include-unconfigured` includes
projects without a `utilitas.yaml`. Publishing to a public registry cannot be
undone, so `--write` is required before anything is uploaded.

### owners

Resolves the owners of a path from the workspace's CODEOWNERS file.

```sh
utilitas owners services/api/main.go
```

```
services/api/main.go	@org/backend
```

#### owners validate

Checks the workspace CODEOWNERS file and reports every problem at once: a pattern using
a form CODEOWNERS does not support, which makes the whole line skipped
(`unsupported-pattern`), an owner that is not a `@handle`, `@org/team`, or email
(`invalid-owner`), and a rule a later rule's pattern fully covers, so it can never match
(`shadowed`). On a clean file it prints an all-clear; otherwise it lists every problem
with its line number and exits non-zero. Pass `--json` for structured output.

```sh
utilitas owners validate
```

```
line 3: invalid-owner: owner "bob" is not a handle, team, or email
line 4: unsupported-pattern: pattern "!vendor/" uses a form CODEOWNERS does not support, so the line is skipped
Error: 2 CODEOWNERS problem(s)
```

A line carrying a pattern and no owner is not a problem: that is how CODEOWNERS leaves a
path unowned, so `owners` reports no owners for it.

### check

Lints the workspace and reports every problem at once. It parses every `utilitas.yaml`
strictly, builds the dependency graph, and reports every dependency cycle and every
`dependency_constraints` rule a project's transitive dependencies break. On success it
prints a one-line summary; otherwise it lists every cycle and violation and exits
non-zero. Pass `--json` for structured output.

```sh
utilitas check
```

```
no cycles or constraint violations: 2 rule(s), 5 project(s)
```

A dependency cycle names the projects in the loop, started at the smallest; a violation
names the source project, the dependency that breaks the rule, and why:

```
dependency cycle: api -> web -> api
constraint violation: auth depends on web, which matches denied pattern "apps/**"
Error: 1 cycle(s), 1 constraint violation(s)
```

Each strongly-connected tangle of projects is reported as one cycle, so a knot of
mutual dependencies produces a single line rather than one per internal loop.

A malformed config (an unknown or misspelled key, a workspace-level key in a project
file, an unresolvable `depends_on`) is reported with the file that caused it and stops
the check before it lints the graph:

```
Error: services/api/utilitas.yaml: line 2: unknown field "task"
```

With `--json`, the cycles and violations are emitted as data:

```json
{
  "cycles": [["api", "web", "api"]],
  "violations": [
    { "source": "auth", "target": "web", "reason": "matches denied pattern \"apps/**\"" }
  ]
}
```

See [Dependency constraints](#dependency-constraints) for the rule format.

### cache

Manages the on-disk task cache under `.utilitas/cache/`. It has one subcommand.

`cache prune` evicts entries to fit the limits configured in the workspace-root
`utilitas.yaml` (see [Cache limits](#cache-limits)). It removes entries past the TTL,
then evicts the least-recently-used entries until the total fits `max_size`, and prints
what it removed:

```sh
utilitas cache prune
```

```
pruned 3 cache entries, freed 4194304 bytes
```

`run` already applies these limits automatically (see [Cache limits](#cache-limits)), so this
command is for explicit or scheduled cleanup, for example in CI. With no `cache` limits
configured, it removes nothing. The reasoning is recorded in
[ADR 0022](docs/adr/0022-automatic-cache-eviction.md).

## Project configuration

Projects are auto-detected by convention from native manifests:

- Go: `go.mod`
- Node.js: `package.json`
- Python: `pyproject.toml`
- Java (Maven): `pom.xml`
- Java (Gradle): `build.gradle`, `build.gradle.kts`

A directory containing one of these is a project. Its name and dependencies come
from the manifest. Discovery skips paths matched by `.gitignore` (root or nested),
so directories like `node_modules` are not searched. An optional `utilitas.yaml` in
the project directory overrides the name and adds fields:

```yaml
# services/api/utilitas.yaml
name: api                       # overrides the manifest-derived name
version: 2.1.0                  # published version, bumped by `utilitas version --write`
depends_on:                     # explicit dependencies by project name
  - example.com/db
  - worker                      # can cross language boundaries
tasks:                          # the project's complete task set (replaces the defaults)
  build: go build -tags prod ./...
  test: go test -race ./...
always_run:                     # task names that bypass the cache for this project
  - deploy
```

A task named in `always_run` runs every time and its result is never cached, for a
task with side effects or one that reads outside the workspace (a deploy, an
end-to-end run, a smoke check) where a cache hit would be wrong. The marking is
per-project and per-task: the project's other tasks still cache, and the same task in
another project is unaffected. To disable the cache for a single run instead, use
`utilitas run --no-cache`.

All fields are optional. A project with no `utilitas.yaml` is still discovered and
uses its manifest identity and the default tasks for its language, but it is not
managed by default; see [Opt-in projects](#opt-in-projects).

`utilitas.yaml` is parsed strictly: an unknown or misspelled key is an error rather
than a silently ignored field, so a typo fails loudly instead of changing nothing.
`global_dependencies`, `versioning`, and `dependency_constraints` are workspace-level
keys and belong only in the root file; they are rejected in a project's config. Run
[`utilitas check`](#check) to check every config across the workspace at once.

### Opt-in projects

Management is opt-in: a project is managed only when it declares a `utilitas.yaml`.
The project-oriented commands (`list`, `affected`, `graph`, `version`, `changelog`,
`tag`, `release`, `run`) act on the opted-in set by default. This keeps directories that
should not be managed, such as the workspace root, a module built by another tool,
or a dependency-only package, out of runs and cache hashing. An unconfigured
project is neither hashed nor run, its inferred dependency edges drop with it, and a
`depends_on` naming an unconfigured project is an error.

Pass `--include-unconfigured` to any of those commands to include every discovered project instead.
`utilitas owners` and `utilitas onboarding` always see every project: `owners`
resolves a path against CODEOWNERS, and `onboarding` auto-discovers every project so
it can scaffold the `utilitas.yaml` files. Opting a project in or out is then a
matter of keeping or deleting its scaffolded file.

### Dependencies

Dependencies are inferred from native manifests within a single ecosystem: a
`go.mod` require that resolves to another in-repo Go module, a `package.json`
dependency whose name matches an in-repo Node project, the equivalent for Python,
a Maven `<dependency>` matched by `groupId:artifactId`, and a Gradle
`project(':name')` reference matched by module path. Dependencies outside the
repository are ignored.

Edges that cross language boundaries cannot be inferred and are declared with
`depends_on`. A `depends_on` entry that names a project that does not exist is an
error, and a dependency cycle is rejected by the project-oriented commands.
[`utilitas check`](#check) lists every cycle at once.

### Global dependencies

Some files are shared across the workspace and belong to no single project: a root
lockfile, a shared `Dockerfile`, CI config, or the top-level `go.work`. A change to
one can affect every project, but no dependency edge expresses that. Declare these
as `global_dependencies` at the top level of the workspace-root `utilitas.yaml`:

```yaml
# utilitas.yaml (workspace root)
global_dependencies:
  - go.work
  - Dockerfile
  - .github/workflows/**
```

When a changed file matches any of these globs, `affected` and `run` treat every
managed project as affected. The globs are anchored to the workspace root and
matched against file paths: `*`, `?`, and character classes match within a path
segment, and `**` matches across segments, so `.github/workflows/**` covers that
whole directory tree. This mirrors Turborepo's `globalDependencies` and Nx's
`sharedGlobals`. Versioning, changelog, and tagging are unaffected: a shared-file
change does not bump every project's version.

### Dependency constraints

Boundary rules restrict which projects may depend on which. Declare them as
`dependency_constraints` at the top level of the workspace-root `utilitas.yaml`. A rule
selects source projects by a path glob over their directory and constrains what those
projects may depend on, transitively, with an `allow` list, a `deny` list, or both:

```yaml
# utilitas.yaml (workspace root)
dependency_constraints:
  - source: "libs/**"          # projects whose directory matches this glob
    allow:                     # may depend only on projects matching these globs
      - "libs/**"
      - "utils/**"
  - source: "apps/**"
    deny:                      # must not depend on projects matching these globs
      - "apps/**"
```

Each rule sets `source` and at least one of `allow` and `deny`. The globs are anchored to
the workspace root and matched against a project's directory, with the same syntax as
`global_dependencies`: `*`, `?`, and character classes match within a path segment, and
`**` matches across segments. A path with no wildcard names a single directory.

For every project matching `source`, [`utilitas check`](#check) inspects every project it
transitively depends on. A dependency is a violation when it matches a `deny` glob, or when
`allow` is set and it matches none of the `allow` globs. `deny` takes precedence within a
rule, so a dependency matching both is a violation. A project matching several `source`
globs is checked against each matching rule.

This mirrors Nx's `depConstraints`, with projects selected by a path glob over their
directory rather than a per-project tag. The reasoning is recorded in
[ADR 0018](docs/adr/0018-path-glob-dependency-constraints.md).

### Cache limits

The on-disk task cache under `.utilitas/cache/` grows as tasks run. Bound it by declaring
`cache` at the top level of the workspace-root `utilitas.yaml`:

```yaml
# utilitas.yaml (workspace root)
cache:
  max_size: 1GiB   # byte size: B, KiB/MiB/GiB/TiB or KB/MB/GB/TB (both binary), or a bare count
  ttl: 720h        # Go duration, expressed in hours, so 720h is 30 days
```

Both fields are optional; an absent field means no limit on that axis. When they are set,
every `run` enforces them automatically: it removes entries older than `ttl`, then evicts the
least-recently-used entries until the cache fits `max_size`. A cache hit refreshes an entry's
age, so "least recently used" tracks reads as well as writes. The cleanup runs alongside the
tasks and is joined after the summary prints, so it adds no time the user waits on. With no
`cache` config, nothing is evicted. [`utilitas cache prune`](#cache) runs the same eviction on
demand. The reasoning is recorded in [ADR 0022](docs/adr/0022-automatic-cache-eviction.md).

### Tasks

Each language has default task commands:

| Language      | `build`             | `test`           |
| ------------- | ------------------- | ---------------- |
| Go            | `go build ./...`    | `go test ./...`  |
| Node.js       | `npm run build`     | `npm test`       |
| Python        | `python -m build`   | `pytest`         |
| Java (Maven)  | `mvn -q -B compile` | `mvn -q -B test` |
| Java (Gradle) | `gradle -q assemble`| `gradle -q test` |

A project's `tasks` map is its complete task set: when present, it replaces the
language defaults rather than merging with them. A project that lists some tasks
has no other tasks, so a default like Node's `npm test` does not apply to it unless
the map declares `test`. A project that declares an empty map (`tasks: {}`) defines
no tasks at all.

`run <task>` skips a project that does not define the task, reporting it as `n/a`
rather than failing the run. This lets a task run across a workspace where only some
projects define it: those that do run, the rest are `n/a`.

## Ownership

Ownership is read from a `CODEOWNERS` file, searched for at `CODEOWNERS`,
`.github/CODEOWNERS`, then `docs/CODEOWNERS`. Each non-comment line is a path
pattern followed by one or more owners. The last matching line wins, following
GitHub CODEOWNERS semantics.

```
# CODEOWNERS
*        @org/platform
/web/    @org/frontend
*.go     @org/backend
```

Patterns follow the CODEOWNERS spec, which borrows most of gitignore's syntax:

| Pattern | Matches |
| --- | --- |
| `*` | every path |
| `*.js` | any `.js` file, at any depth |
| `/docs/` | everything under the root `docs` directory |
| `docs/*` | files directly in the root `docs` directory, nothing deeper |
| `docs/api/` | everything under the root `docs/api` directory |
| `apps/` | everything under an `apps` directory, at any depth |
| `**/logs` | any `logs` directory at any depth, and everything under it |
| `apps/*/src/` | everything under a `src` directory one level below the root `apps` |

A pattern is anchored to the workspace root when it starts with a slash or carries one
anywhere but its end; otherwise it matches at any depth. A trailing slash names a
directory and owns everything below it. A `*` matches within one path segment and a `**`
spans zero or more segments, so `docs/*` never reaches into a subdirectory while `**/logs`
matches at any depth.

The spec excludes four gitignore forms: `!` negation, `[ ]` and `[! ]` character ranges,
and escaping a leading `#` with a backslash. A line using one is invalid, so it is skipped
and `owners validate` reports it as `unsupported-pattern`.

## How it works

The tool follows hexagonal (ports and adapters) architecture. The domain is
framework-free and pure: the project model, the dependency graph, affected-project
computation, version-bump computation, cache-key computation, and ownership matching
are all pure functions over data. Adapters sit at the edges: the filesystem (through
the `io/fs` port), git, the command runner, and the cache store. The CLI is the
inbound adapter. An architecture test fails the build if any domain package imports
an adapter or a framework.

### Affected detection

Changed files come from `git diff` between the merge-base of the base ref and HEAD
and the working tree, so committed branch changes and uncommitted edits both count.
Each changed file is mapped to its nearest enclosing project. A project is affected
when its own files changed or when a project it transitively depends on is affected.
A changed file matching one of the workspace's [global dependencies](#global-dependencies)
affects every project, whatever the graph.

### Caching

Each project and task has a cache key computed from the hash of the project's files,
the resolved command, and the cache keys of its dependencies. A change anywhere
upstream changes the key, which keeps the cache transitively correct. A cache hit
replays the stored exit code and output and skips execution; a miss runs the task
and stores a successful result. Each entry is written atomically, to a temporary
file that is renamed into place, so an interrupted write leaves the previous entry
intact instead of a half-written file. The cache lives under `.utilitas/cache/`. The
reasoning is recorded in [ADR 0002](docs/adr/0002-transitive-cache-key-and-affected-model.md).

When the root config sets `cache` limits, every `run` evicts entries to fit them, evicting
least-recently-used entries first. The cleanup overlaps task execution, so it adds no time the
user waits on, and [`utilitas cache prune`](#cache) runs the same eviction on demand. See
[Cache limits](#cache-limits) and [ADR 0022](docs/adr/0022-automatic-cache-eviction.md).

### Versioning

The repository uses a single-version policy: in-repo dependencies are referenced by
name and always build against the current source, so there is no internal version
pinning. A version number exists for publishing a project to consumers outside the
repository, and it is stored in the project's `utilitas.yaml`. The reasoning is
recorded in [ADR 0001](docs/adr/0001-single-version-policy-for-in-repo-dependencies.md).
On release the same version is written into a Node project's `package.json`, and
[publish](#publish) uploads each released project to its registry. That design is
recorded in [ADR 0016](docs/adr/0016-publish-to-registries-and-sync-native-manifest-versions.md).

A `versioning` key at the top level of the workspace-root `utilitas.yaml` selects how
the release commands (`version`, `changelog`, `tag`, `release`) version the workspace.
It is `independent` by default, or `lockstep`:

```yaml
# utilitas.yaml (workspace root)
versioning: lockstep   # default: independent
```

- `independent` versions each project on its own. Its commit range runs from its own
  most recent `<name>@<version>` tag reachable from HEAD, or its full history when it
  has none yet, so each project is bumped from its own last release. Bumps cascade to
  dependents through the graph.
- `lockstep` versions the whole workspace together. The commit range is the single
  most recent tag reachable from HEAD. The next version is the highest current version
  among the managed projects, incremented by the highest bump across that range; every
  managed project is written to that one version, converging any drift, and each is
  tagged at it.

Both modes tag per project as `<name>@<version>` and write per-project changelogs. An
explicit `--base` overrides the range with one shared baseline in either mode. This is
recorded in [ADR 0017](docs/adr/0017-versioning-mode-selects-the-release-baseline.md).

## Limitations

This is a proof of concept. Known boundaries:

- The command runner uses `sh -c`, so it is POSIX-only and does not run on Windows.
- A project rooted at the repository root hashes nested projects' files into its
  cache key, so its key is broader than strictly necessary.
- Python dependency matching is exact and does not apply PEP 503 name normalization.
- Gradle discovery parses the build DSL heuristically. It resolves module identity
  from `settings.gradle`/`settings.gradle.kts` (`include` paths and
  `rootProject.name`) and reads `project(':name')` references as in-repo
  dependencies. It does not resolve `projectDir` relocations, `project(':x').name`
  renames, or multi-line `include(...)` argument lists, and it ignores external
  `group:artifact:version` coordinates, which point outside the repository.
- Cache writes are best-effort: a failed write does not fail the task. Eviction is best-effort
  too: `run` applies the configured size and TTL limits automatically, and a failed prune is
  logged without failing the run.
- `.gitignore` handling reads the root and nested files, each governing its own
  subtree, and supports component names, a trailing slash for directories only,
  leading-slash and embedded-slash anchoring, a leading `**/` or trailing `/**`
  for any depth, globs within a segment, and negation (`!`) with last-match-wins.
  A `**` in the middle of a pattern matches a single path segment rather than any
  number of them.
- Default tasks assume the relevant toolchain (`go`, `npm`, `pytest`, `mvn`,
  `gradle`) is installed.
- In `lockstep` mode the release commands compute the range from the single most recent tag
  reachable from HEAD, so a project released before that tag has its earlier commits omitted.
  This is by design for lockstep, which versions the workspace as a unit; use the default
  `independent` mode for per-project baselines. See
  [ADR 0017](docs/adr/0017-versioning-mode-selects-the-release-baseline.md).
- `publish` uploads npm and PyPI packages; Go modules are published by their pushed tag. It does
  not query the registry first, so a version already published is re-attempted and the registry's
  duplicate-version error is surfaced. See
  [ADR 0016](docs/adr/0016-publish-to-registries-and-sync-native-manifest-versions.md).

# 0024. Bootstrap scaffolds a hexagonal Go monorepo

## Status

superseded by 0027

## Context

utilitas manages existing monorepos but had no way to create one or to add a new application in
the layout it expects. Standing up a new Go service in a ports-and-adapters shape meant copying
an existing project by hand.

The `onboarding` command (ADR is implicit in `internal/onboarding`) brings an existing
repository up to utilitas conventions: it adds `.gitignore`, `CODEOWNERS`, and a `utilitas.yaml`
for each discovered project. It does not generate a new project structure.

Several forces shaped the design:

- A generated application must be discoverable by utilitas, which treats any directory holding a
  recognized manifest (here `go.mod`) as a project.
- The scaffold should demonstrate the hexagonal boundary this repository enforces, not just lay
  down empty directories.
- A fresh application should build and pass its own tests immediately, without network access or
  a first `go mod tidy`.

## Decision

Two subcommands sit under `bootstrap`. `bootstrap repo <name>` writes the workspace root
(`go.work`, `utilitas.yaml`, `.gitignore`, `README.md`). `bootstrap app <name>` writes one Go
application. `bootstrap repo` writes the root only; the first and every later application comes
from `bootstrap app`, so the two commands compose rather than one seeding the other.

Applications are flat per-app modules. Each application is its own Go module at the repository
root (`<name>/go.mod`), tied together by the root `go.work`. Each `go.mod` is a project utilitas
discovers, and cross-application edges use `go.mod` requires or `depends_on`. A single root
module was rejected because utilitas would then see one project rather than a monorepo of
projects. An `apps/` grouping directory was rejected to keep the layout flat.

Each application mirrors this repository's own layout: `cmd/<name>/main.go`, a domain package
under `internal/`, `internal/usecases`, `internal/adapters`, and
`internal/architecture/boundary_test.go`. The application name may contain hyphens: the
directory, module path, and binary keep them, while the domain package drops them to stay a
valid Go package identifier, so `my-service` yields the package `myservice` under
`internal/myservice`.

The module path is derived from the repository's `origin` git remote:
`git@github.com:org/repo.git` and `https://github.com/org/repo` both yield `github.com/org/repo`,
with the application name as the final path segment. A `--module` flag overrides the prefix, and
the command errors when neither a remote nor the flag is available. Storing a module prefix in
the root `utilitas.yaml` was rejected to avoid widening the config schema; requiring `--module`
on every invocation was rejected as less ergonomic. Git is read only at the CLI edge through the
`git` adapter (`RemoteURL`); the domain normalizes the URL with the pure
`ModulePrefixFromRemote`.

The layering follows ADR 0021. `internal/bootstrap` is the framework-free domain: `PlanRepo` and
`PlanApp` return a plan of file actions, mirroring `onboarding.Action`. `usecases.BootstrapRepo`
and `usecases.BootstrapApp` wire `fs.FS`. The CLI writes the files, supports `--dry-run`, and
never overwrites an existing file: an existing file is skipped and `go.work` is updated
idempotently.

The generated application is dependency-free. Its `boundary_test.go` uses only the standard
library `testing` and `go/parser`, not `stretchr/testify` (ADR 0023). A fresh application
therefore has an empty `require` block and builds and tests offline. ADR 0023's testify
convention is this repository's own; the scaffold is a separate project whose first commit should
carry no third-party dependency.

## Consequences

- `utilitas bootstrap repo` followed by `utilitas bootstrap app` produces a workspace whose
  application compiles and passes its boundary test with no network access. A CLI smoke test
  asserts this end to end by running `go build` and `go test` against the generated module.
- Every scaffolded application enforces the hexagonal boundary from its first commit: a domain
  package that imports the adapters package fails `go test`.
- The module path depends on the `origin` remote being set, or on `--module`. A brand-new
  repository created by `bootstrap repo` has no git remote yet, so `bootstrap app` there needs
  `git remote add origin ...` first or an explicit `--module`.
- The scaffold's boundary test restates utilitas's own logic in a standard-library-only form.
  The two can drift; the generated version is intentionally simpler (one forbidden import, no
  cobra or pflag guard) because a fresh application has no adapter framework yet.
- The generated `go.mod` and `go.work` pin the Go version of the toolchain that ran `bootstrap`,
  read from `runtime.Version()` at the CLI edge.

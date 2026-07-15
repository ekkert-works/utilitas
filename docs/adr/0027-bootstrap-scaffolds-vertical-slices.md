# 0027. Bootstrap scaffolds vertical slices

## Status

accepted

Supersedes 0024.

## Context

ADR 0024 established `bootstrap repo` and `bootstrap app` and the shape each scaffolds. It laid
down a horizontal per-app layout: a single domain package `internal/<name>`, a shared
`internal/usecases` layer, and a shared `internal/adapters` layer, each a `doc.go` stub with no
code.

The hexagonal architecture guidance the scaffold is meant to demonstrate was revised to
prescribe vertical slices: one package per user-facing operation, each holding its own use case
and the narrow outbound ports it consumes, with no shared use-cases layer above the slices. A
single adapter satisfies several slices' ports structurally, so nothing is shared between
slices. The old horizontal layout now contradicts the guidance it exists to teach.

The forces from 0024 still hold: a generated application must be discoverable by utilitas
(a directory with a `go.mod`), must build and pass its own tests offline with no third-party
dependency, and should demonstrate the boundary rather than lay down empty directories.

## Decision

The decisions from 0024 that are unchanged: two subcommands (`bootstrap repo`, `bootstrap app`)
that compose; flat per-app modules, each its own Go module tied together by the root `go.work`;
the module path derived from the `origin` git remote with a `--module` override; the layering
from ADR 0021 (`PlanRepo`/`PlanApp` return a plan of file actions the CLI writes, never
overwriting an existing file); and a dependency-free scaffold whose `boundary_test.go` uses only
the standard library (ADR 0023's testify convention is this repository's own).

What changes is the per-app layout. `bootstrap app <name>` scaffolds a vertical-slice
application:

- `cmd/<name>/main.go` is the composition root. It builds the adapters and passes them into the
  slices, then runs one.
- `internal/greet/` is one example vertical slice: `greet.go` holds the `Greet` use case and the
  `Greetings` outbound port it consumes, declared in the same package. `greet_test.go` drives
  the slice through an in-test fake of the port, so the scaffold ships a passing unit test that
  needs no adapter.
- `internal/adapters/adapters.go` is an outbound adapter, `InMemoryGreetings`, that implements
  the slice's `Greetings` port from a map. It satisfies the port structurally, so it never
  imports the slice, and it returns a domain-facing error (`ErrGreetingNotFound`), demonstrating
  where an adapter translates infrastructure failure.
- `internal/architecture/boundary_test.go` is unchanged. It already treats every directory under
  `internal/` except `adapters` and `architecture` as domain, so a slice that imports the
  adapters package fails the build.

The example slice uses a repository/store port shape (`Lookup(key) (string, error)`) rather than
a pure value provider, so the scaffold also shows the infrastructure-error boundary a real slice
crosses.

The example slice's package is a fixed name, `greet`, not derived from the application name. A
slice is named after an operation, not the application, so the app name no longer names a Go
package. `validAppName` still requires the name to reduce to a valid identifier; the conservative
rule is kept to avoid widening the change. A hyphenated name keeps the hyphen in the directory,
module path, and binary, and the slice keeps its fixed name either way.

## Consequences

- A freshly bootstrapped application demonstrates a vertical slice end to end: a use case, its
  port, an adapter that implements the port, a composition root that wires them, and a passing
  test. `utilitas bootstrap repo` followed by `utilitas bootstrap app` produces a workspace that
  compiles and passes its tests offline; the CLI smoke test asserts this by running `go build`
  and `go test` against the generated module.
- The scaffold no longer emits empty `doc.go` stubs or a shared use-cases layer. A developer
  copies the `greet` slice to add an operation rather than filling in a horizontal layer.
- The example slice is named `greet`, unrelated to the application name, so the developer renames
  or replaces it. This is the cost of naming slices after operations rather than the app.
- The scaffold's boundary test still restates utilitas's own logic in a standard-library-only
  form, and the two can still drift, as noted in 0024.

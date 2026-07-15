# 0028. Convert the use-case layer to vertical slices

## Status

proposed

Proposed to supersede 0021.

## Context

ADR 0021 established a horizontal use-case layer: `internal/usecases` is a single package that
holds all thirteen application services (`ListProjects`, `Run`, `Affected`, `BuildGraph`,
`ResolveOwners`, `Check`, `PlanVersions`, `PlanChangelogs`, `PlanTags`, `Release`, `PlanPublish`,
`PlanOnboarding`, `PruneCache`), with adapter construction centralized in the `app` composition
root under `internal/cli`.

The hexagonal architecture guidance the repository follows was revised to prescribe vertical
slices: one package per user-facing operation, each holding its own use case and the narrow
ports it consumes, with no shared use-case layer above the slices. ADR 0027 already moved the
`bootstrap` scaffold to that shape, so `utilitas bootstrap app` now generates a vertical-slice
application. The generator produces a structure its own repository does not follow. `internal/usecases`
is the flat, shared use-case layer the guidance steers away from.

The forces from 0021 still hold. Each command's feature must stay framework-free and testable
without cobra, `io.Writer`, or `slog`. The following constraints shape the conversion:

- The boundary test in `internal/architecture/boundary_test.go` treats every directory under
  `internal/` except `adapters`, `cli`, and `architecture` as domain. A new slice package under
  `internal/` is guarded as domain with no change to that test.
- `releaseplan.go` (`releaseConfig`, `planEntries`, `changelogFor`) is shared across the four
  release operations (`PlanVersions`, `PlanChangelogs`, `PlanTags`, `Release`).
- Three ports are declared inside `internal/usecases` today: `CommitSource` (consumed by the four
  release operations), `ReleaseEffects` (consumed by `Release`), and `CachePruner` (consumed by
  `PruneCache`). Other ports (`task.Runner`, `task.CacheStore`, `publish.Publisher`) already sit
  in domain packages outside the use-case layer.
- Several use-case names match an existing domain package name (`owners`, `graph`, `affected`,
  `version`, `onboarding`, `publish`). A slice cannot share a directory with the domain package
  it consumes.

## Decision

Move each application service out of the flat `internal/usecases` package into its own
`internal/<operation>` slice package, carrying the ports it consumes. Remove `internal/usecases`
once the last service leaves it. The domain packages (`project`, `graph`, `affected`, `version`,
`task`, `owners`, `onboarding`, `publish`, `constraints`, `glob`) stay shared and keep their
current names. Vertical slices remove the shared use-case layer; a domain package imported by
several slices is allowed.

### Slice boundaries

Seven operations become one slice each: `Run`, `Affected`, `ResolveOwners`, `Check`,
`PlanPublish`, `PlanOnboarding`, `PruneCache`. Each holds its use case, its tests, and any port
it owns. `PruneCache` carries `CachePruner`, and `PlanPublish` carries its write-side partner
`ApplyPublish`.

The `ListProjects` use case is not a slice. It selected the workspace's managed projects
(discover, then keep the opted-in set unless `includeAll`), and eight of the other use cases
called it, so it was a shared domain selection rather than one command's feature. That selection
moves into the domain as `project.Managed(fsys, includeAll)`. Every slice that needs the managed
set calls it, and the `list` command calls it directly, so no slice depends on another slice and
there is no `list` slice.

The graph queries (`BuildGraph`, `ShowProject`, `WhyPath` with `ProjectDetail` and
`DependencyPath`) become a single graph slice, since they read the same graph and back the
`graph`, `graph show`, and `graph why` commands.

The four release operations (`PlanVersions`, `PlanChangelogs`, `PlanTags`, `Release`, with their
write-side partners `ApplyVersions` and `ApplyChangelogs`) become a single `internal/release`
slice. They share the `releaseplan.go` planning core and the `CommitSource` and `ReleaseEffects`
ports, so those move into the release slice alongside the services.

The bootstrap operation (`BootstrapRepo`, `BootstrapApp`) needs no new slice. `internal/bootstrap`
already holds the planning logic (`PlanRepo`, `PlanApp`) that is the bootstrap slice; the two
use-case functions are pass-throughs that add nothing. They are removed, the bootstrap command
calls `bootstrap.PlanRepo` and `bootstrap.PlanApp` directly, and the duplicate wrapper tests go,
since `internal/bootstrap/bootstrap_test.go` already covers the planning behavior.

### Naming

A slice is named after its operation. Where the operation name matches the domain package the
slice consumes, the slice takes a distinct operation-oriented name and the domain package keeps
its noun name. The slice packages are `run`, `check`, `prunecache`, `resolveowners`,
`planpublish`, `planonboarding`, `affectedprojects` (the `affected` domain keeps its name),
`graphdetail` (the `graph` domain keeps its name), and `release`.

### Ports move with their consumers

`CommitSource` and `ReleaseEffects` move from `internal/usecases` into `internal/release`.
`CachePruner` moves into the prune-cache slice. `internal/cli/app.go` updates its wiring to the
new package paths as each slice moves.

### Scope kept narrow

Two changes are deferred so this migration stays a behavior-preserving move:

- Restating the domain-package ports (`task.Runner`, `task.CacheStore`, `publish.Publisher`) as
  per-slice interfaces. Those ports already sit outside the use-case layer, so they do not block
  the split.
- Folding a single-consumer domain package (for example `owners`, `onboarding`, `constraints`)
  into the slice that consumes it. Each fold is its own later change.

### Rejected alternative

Splitting the four release operations into four separate slice packages that share a common
`releaseplan` package. That common package would hold the planning core and the `CommitSource`
and `ReleaseEffects` ports consumed by all four, which reintroduces a shared layer above the
sub-slices, the structure this ADR removes. A single `release` slice keeps the shared planning
core in the slice that owns it.

## Consequences

- `utilitas` follows the vertical-slice structure its `bootstrap` scaffold generates, closing the
  gap ADR 0027 opened.
- Each operation's use case, ports, and tests sit in one package, so a change to one command
  touches one slice.
- `internal/usecases` is removed, so no shared use-case layer remains for a new command to extend.
- The four release operations share the `internal/release` package. A change to the release
  planning core touches all four, reflecting their coupling.
- Domain packages stay shared, so a change to `project` or `graph` still reaches every slice that
  imports them. Vertical slices localize the use-case layer; the domain stays shared.
- Each slice extraction updates the CLI command file that calls the service, and `app.go` for
  slices whose ports are constructed there (`PruneCache`, release). The boundary test needs no
  change, since it already guards every non-adapter directory under `internal/` as domain.
- ADR 0021 is superseded. Its status changes to `superseded by 0028` when this ADR is accepted.

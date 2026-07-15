# 0021. A use-case layer behind self-registering commands

## Status

superseded by 0028

## Context

`internal/cli/root.go` built every cobra command inline: it declared each command's flags,
wrote its `RunE`, constructed the concrete adapters inside that `RunE`, and added the twelve
commands in one call. Alongside it, each command's `RunX` handler mixed three jobs in one
function: composing the domain packages (discover, graph, affected, plan), formatting the
output (JSON, tables, color, streaming), and emitting telemetry through `slog`.

Two costs followed. `root.go` was a single long function that every new command extended, and
the feature logic of each command was reachable only through the CLI adapter, so it could not
be driven or tested independently of cobra, `io.Writer`, and `slog`.

## Decision

A command's feature is a framework-free use case. `internal/usecases/` holds one application
service per command (`ListProjects`, `Run`, `Affected`, `BuildGraph`, `ResolveOwners`,
`Check`, `PlanVersions`, `PlanChangelogs`, `PlanTags`, `Release`, `PlanPublish`,
`PlanOnboarding`). Each takes an `fs.FS` and the ports it needs, composes the domain packages,
and returns a structured result. It imports no adapter, no CLI code, and no `slog`. Because
`internal/usecases/` is top-level under `internal/`, the boundary test guards it as domain
with no change to that test.

Commands self-register. Each command builds itself in its own file under `internal/cli/` and
appends its factory to a package registry from an `init` function; `root.go` binds the
persistent flags into an `app` composition root and adds every registered command. Cobra sorts
help alphabetically, so registration order is not user-visible.

Adapter construction is centralized in the `app` composition root, not scattered per command.
`app` exposes accessors (`runner`, `cache`, `publishers`, `releaseEffects`, `writeFile`,
`createTag`, `workspace`, `logger`) that build the concrete adapters from the parsed `--root`,
so no adapter literal appears in a command file.

Each command keeps a `RunX` presenter: it wires the ports and callback seams, calls the use
case, formats the result, and emits telemetry. Progress that must happen during execution
flows through ports: the `run` use case forwards the `Start`, `Report`, and `Stream` seams so
the CLI wires `slog` and live streaming into them without the use case knowing about either.

The release commands share one planning path (`ReleaseOption`, `planEntries`, `changelogFor`).
That layer moved into `internal/usecases` as a unit, with the four release use cases built on
its unexported helpers, so `version`, `changelog`, `tag`, and `release` were extracted together
rather than piecemeal.

## Consequences

- Each command's feature has fast tests through its use case, driven by `fstest.MapFS` and fake
  ports, with no cobra, `io.Writer`, or `slog` in the loop.
- The boundary test fails the build if a use case reaches for an adapter, the CLI, or cobra, so
  the domain-core rule holds without anyone policing it by eye.
- `root.go` no longer grows with each command; a new command is one self-registering file plus
  its use case.
- Adapter construction still lives in the CLI, in the `app` composition root. Making the CLI a
  truly thin wrapper by lifting `app` out is future work, not done here.
- The CLI keeps a presenter per command. The split is use case (domain core) versus presenter
  (formatting and telemetry) versus command (flags and registration); the presenter is the
  glue, so it is thin but not empty.

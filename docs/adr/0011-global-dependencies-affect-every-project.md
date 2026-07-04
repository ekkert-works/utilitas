# 0011. Global dependencies mark every project affected

## Status

accepted

## Context

Affected detection maps each changed file to its nearest enclosing project and propagates
through the dependency graph (see ADR 0002). Some files belong to no single project and are
shared across the workspace: a root lockfile, a shared `Dockerfile`, CI config, the top-level
`go.work`, or the root `utilitas.yaml`. A change to one of these reaches projects only through
explicit `depends_on` edges, so the affected set is under-reported. Missing an affected project
is a correctness hole in the tool's core value, and correctness is a stated goal alongside
speed.

No root workspace config exists yet; workspace-level defaults are tracked separately (issue
#50). This feature needs a source for the glob list before that lands.

## Decision

Add a `global_dependencies` glob list at the top level of the workspace-root `utilitas.yaml`.
When any changed file matches any glob, every managed project is affected, bypassing the graph.

- Matching semantics: patterns are anchored to the workspace root and matched against file
  paths. `path.Match` handles `*`, `?`, and character classes within a path segment; a `**`
  segment matches zero or more segments. This mirrors Turborepo's `globalDependencies` and Nx's
  `sharedGlobals`. The predicate is pure over the changed-file list (`internal/affected`).
- Config source: the list is read at the edge by `project.ReadGlobalDependencies`, as
  workspace-level config kept separate from the per-project config model. This is an interim
  home. The broader root workspace config (#50) will absorb it without changing the domain
  predicate.
- Scope: the `affected` and `run` commands only. In `run`, the affected set expands to all
  projects, which also expands the cache-key closure, so a shared-file change invalidates every
  cache. Versioning, changelog, and tagging are unchanged; they attribute commits to projects
  by ownership, a separate concern.

## Consequences

- A change to a shared file correctly marks every project affected and invalidates every
  project's cache, closing the under-reporting hole. Verified by tests that change a file owned
  by no project and assert every project is affected and run.
- The expansion is deliberately coarse: any match affects everything, so an overly broad glob
  (`**`) turns every change into a full-workspace run. Breadth is the user's choice.
- Versioning intentionally ignores global dependencies: a shared-file change must not bump every
  project's version, which would break the single-version publishing model (ADR 0001).
- Rejected alternatives: extending the per-project config struct with the field (smears
  workspace-level config into the `Project` model and couples to the root project being in the
  managed set); a CLI-only `--global-dep` flag (not persistent, and the issue calls for a
  config-sourced list); blocking on #50 (the domain predicate is valuable now and #4 is tracked
  independently).

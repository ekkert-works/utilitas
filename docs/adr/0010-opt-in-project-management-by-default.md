# 0010. Opt-in project management by default

## Status

accepted

Supersedes [0005](0005-opt-in-project-management.md). The `--all` flag was renamed to
`--include-unconfigured` in [0014](0014-streamline-affected-run-flag-surface.md).

## Context

ADR 0005 kept auto-discovery as the default and added a `--configured` flag to
`run` so a repository could scope a single command to the projects that declare a
`utilitas.yaml`. Only `run` honored it; `list`, `affected`, `graph`, `version`,
`changelog`, and `tag` still reported every discovered project. That split was
noted at the time as an inconsistency to revisit.

In practice the auto-discovered set is the wrong default for most workspaces: a
manifest exists in directories utilitas should not manage (the workspace root, a
module built by another tool, a dependency-only package), and managing a project
rooted at the repository root makes its cache key hash the whole tree. Requiring
the flag on every command to get the useful behavior inverts the ergonomics.

## Decision

Make opt-in the default. A project is managed only when it declares a
`utilitas.yaml`. The project-oriented commands (`list`, `affected`, `graph`,
`version`, `changelog`, `tag`, `run`) default to the opted-in set. A new `--all`
flag on those commands restores full manifest discovery. The `--configured` flag
that ADR 0005 added to `run` is removed; its behavior is now the default and its
inverse is `--all`.

The filter is applied before the dependency graph is built, so an unconfigured
project is neither hashed nor run, its inferred manifest edges drop with it, and an
explicit `depends_on` naming an unconfigured project is an error. This carries
forward the "neither hashed nor run" semantics ADR 0005 gave `--configured`.

`owners` (which resolves a path against CODEOWNERS rather than operating on a
project set) and `onboarding` (which must see every project to scaffold the
`utilitas.yaml` files) keep full discovery.

## Consequences

- The default now manages the intended subset without a flag, and the workspace
  root drops out of runs and cache hashing unless it declares a `utilitas.yaml`.
- Opting a project out (deleting its `utilitas.yaml`) also removes it from the
  affected-detection and cache-key inputs of the projects that depend on it. A
  configured project that depends on an unconfigured one no longer sees that
  dependency's changes by default; `depends_on` on an unconfigured project errors.
  Passing `--all` restores the full graph when that is what a caller wants.
- The `--configured` flag is gone, a breaking change to the `run` command line.
  This is acceptable at the current proof-of-concept stage.
- `onboarding` remains the way to opt projects in: it scaffolds a `utilitas.yaml`
  into every discovered project, and keeping or deleting each file is how a
  repository chooses its managed set.

# 0005. Opt-in project management via --configured

## Status

superseded by 0010

## Context

utilitas discovers a project in every directory that has a native manifest
(`go.mod`, `package.json`, `pyproject.toml`). In some repositories that is too
much: the workspace root has a `package.json` that exists only for another tool, a
Maven module has a placeholder manifest, and dependency-only packages have nothing
to run. Managing these adds noise, and managing a project rooted at the repository
root makes its cache key hash the whole tree.

Inferring opt-in from the presence of a `utilitas.yaml` was considered and
rejected. The config file is already used to add `depends_on` or override a name on
projects that are otherwise auto-discovered, and existing workspaces (and their
tests) mix configured and unconfigured projects and expect all of them discovered.
Treating "has a `utilitas.yaml`" as the opt-in signal for discovery would silently
drop those projects and break dependency resolution.

## Decision

Keep auto-discovery as the default. Add a `--configured` flag to `run` that keeps
only the projects which declare a `utilitas.yaml`; the rest are neither hashed nor
run. `utilitas onboarding` continues to auto-discover every project so it can
scaffold the `utilitas.yaml` files; opting a project in or out is then a matter of
keeping or deleting its scaffolded file.

## Consequences

- A repository can manage a chosen subset of its projects without padding the rest
  with no-op configuration, and the workspace root drops out of both runs and cache
  hashing.
- The opt-in decision is explicit at the call site (the flag), not inferred, so the
  default behavior and the existing mixed-workspace tests are unchanged.
- Only `run` honors `--configured` for now. The other commands (`list`, `affected`,
  `graph`, `version`) still report every discovered project; they could take the
  same flag later if the inconsistency matters.

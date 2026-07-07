# 0017. A versioning mode selects the release baseline

## Status

accepted

Supersedes [0012](0012-release-commands-compare-against-the-last-tag.md).

## Context

[ADR 0012](0012-release-commands-compare-against-the-last-tag.md) defaulted the release
commands to a single global baseline: the most recent tag reachable from HEAD, computed with
`git describe --tags --abbrev=0`. It recorded that choice as interim. The global baseline
under-reports a multi-project repository with staggered releases, because a project released
before that tag has its earlier commits omitted and is under-bumped. ADR 0012 deferred the
correct default to #43, where the versioning model has a home.

Two versioning models were on the table:

- Independent versioning, where each project carries its own version and its own
  `<name>@<version>` tags (see [ADR 0009](0009-local-per-project-release-tags.md)). The correct
  baseline is per-project: each project's range runs from its own latest tag.
- Lockstep versioning, where the whole workspace releases together at one shared version, as
  Lerna and Nx offer. The correct baseline is a single global range.

The tool needed both, selectable per workspace, and the independent per-project baseline was
the correctness fix #75 tracked.

## Decision

Add a `versioning` field to the workspace-root `utilitas.yaml`, valid only in the root file
like `global_dependencies`. It selects the model the release commands (`version`, `changelog`,
`tag`, `release`) use. The value is `independent` (the default) or `lockstep`; any other value
is a configuration error.

- Independent mode ranges each project from its own most recent `<name>@<version>` tag
  reachable from HEAD, or the project's full history when it has no such tag. Each project
  bumps from its own version, bumps cascade to dependents through the graph, and each project
  is tagged `<name>@<version>`. This is the per-project baseline #75 required, and it is the
  default because independent is the tool's versioning model.
- Lockstep mode ranges the whole workspace from the single most recent tag reachable from
  HEAD, the global baseline ADR 0012 defined. The shared next version is the highest current
  version among the managed projects incremented by the highest bump across the range. Every
  managed project is written to that one version, converging any drift, and each is tagged
  `<name>@<version>` at it. Changelogs stay per-project.

An explicit `--base` continues to override the baseline with one shared range in either mode.

## Consequences

- The default baseline changes from the global tag to the per-project tag. For a single-project
  workspace the two are identical, so behavior there is unchanged; a multi-project workspace on
  independent mode now bumps each project from its own last release, which is the #75 fix.
- Independent mode makes one `git describe --match '<name>@*'` and one `git log` call per
  managed project to resolve each range, where the global baseline made one of each. Per
  AGENTS.md, correctness takes priority over speed for the release commands.
- A workspace that wants the previous single-tag-for-everything behavior sets
  `versioning: lockstep`, which also unifies versions across projects. There is no mode that
  reproduces the old global baseline with independent per-project versions, because that
  combination was the under-bumping defect this ADR removes.
- The release commands and the `affected`/`run` commands keep separate baselines: release
  compares against release tags, `affected` and `run` against the base branch.

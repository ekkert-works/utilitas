# 0009. Local, per-project tags for releases

## Status

accepted

## Context

The `version` command computes the next publish version per released project but was
preview-only, with no way to mark a release in git. Marking a release means creating a git tag,
which raises two decisions.

The first is the tag name. A single-project convention is `v1.2.0`, but this monorepo releases
each project independently in one run, so a single `vX.Y.Z` tag cannot say which project it
belongs to. The version plan already identifies each release by the project name shown in
`version` output.

The second is whether the tool pushes the tag. Pushing publishes the tag to the remote, where
others fetch it; undoing a published tag is disruptive and coordination-heavy. Creating a tag
locally is reversible with a single `git tag -d`.

This is distinct from the single-version policy in [ADR 0001](0001-single-version-policy-for-in-repo-dependencies.md).
Those tags do not drive in-repo dependency resolution, which still references projects by name
and builds against current source. These tags mark a project's publish version for consumers
outside the repository.

## Decision

Create annotated git tags named `<name>@<version>` (for example `example.com/api@1.1.0`), one
per released project, using the same project name the `version` command prints. The tag carries
a `Release <name> <version>` message.

Create tags locally only; do not push. A name that already exists is an error rather than being
overwritten. The domain computes the tag names and messages as a pure function over the version
plan; a `git` adapter method creates each tag; a thin CLI handler wires them.

## Consequences

- Each released project gets a distinct, self-describing tag, so multiple projects releasing in
  one run do not collide on a shared `vX.Y.Z`.
- Pushing stays a deliberate, separate step the user runs, so the tool never publishes a
  hard-to-reverse tag on its own.
- Re-running `tag` after a release fails on the existing name instead of silently moving a tag,
  which surfaces an accidental double-release.
- A future `release` command can orchestrate `version`, `changelog`, and `tag` from these same
  pieces, and would own any decision to push.
- Consumers outside the repo can resolve a published version to a commit through the tag,
  without the tool relying on tags for in-repo dependency resolution.

# 0015. A single release command orchestrates version, changelog, and tag

## Status

accepted

## Context

Releasing a project took three separate commands: `version --write` rewrites each
released project's version in its `utilitas.yaml`, `changelog` prepends a section,
and `tag` creates the git tags. Each recomputes the version plan independently, and
the plan is not idempotent across a rewrite of `utilitas.yaml`: `version.Plan` reads
the current version from the config (`plan.go`) and tags at the bumped `Next`
(`tags.go`). So running `version --write` before `tag` or `changelog` makes those
re-read the already-bumped version and bump a second time, tagging one release too
high. The only safe manual order is unwritten and fragile.

Documenting a required command sequence was the obvious alternative. It was rejected:
ordering correctness that depends on an unwritten runbook is a footgun, and the tool
already owns the plan, so it can apply it consistently instead of asking the operator
to.

A combined command also introduces side effects the release commands did not have
before: creating a commit and, optionally, pushing. A local commit and tag are cheap
to undo; a push is outward-facing and hard to reverse.

## Decision

Add a `release` command that computes the version plan once and drives every output
from that single plan:

- By default it previews and changes nothing. `--write` applies it. The gate reuses
  the spelling `version --write` already established.
- Applying runs in order: write versions, write changelogs, one `chore(release):`
  commit that stages only the files the release wrote, then a tag per released project
  on that commit. Tagging the commit means each tag points at a commit that contains
  the bump. The `chore(release):` type never triggers a bump and is excluded from the
  next range, since the tag is created immediately after.
- Before the first write, the command checks that no target tag already exists and
  aborts without changing anything if one does, so a release is all-or-nothing rather
  than leaving files written and committed when a later tag would collide.
- `--push` is opt-in and requires `--write`. It pushes the release commit and the
  tags to `origin` through `git push --follow-tags` after tagging.

Out of scope, and left to their own decisions: publishing to registries (#44) and
creating forge release notes (#45), both one-way doors that warrant their own ADRs.
The commit range is inherited unchanged from the other release commands (the single
most recent tag, [ADR 0012](0012-release-commands-compare-against-the-last-tag.md));
the per-project baseline (#75) is neither fixed nor worsened here.

## Consequences

- One command replaces a three-command runbook, and the double bump is structurally
  impossible because there is a single plan behind every output.
- The tool now creates commits and, when asked, pushes. This is a new class of side
  effect at the CLI edge, wired through `ReleaseEffects` ports (`git.CommitFiles`,
  `git.Push`, `git.TagExists`) so the handler stays testable without real git.
- Rollback for a local run is dropping the release commit and its tags. A pushed
  release is not easily reversible, which is why `--push` is opt-in and gated behind
  `--write`.
- Partial failure is bounded by the pre-flight tag check. A failure after the commit
  (for example a rejected push) leaves a local commit and tags that can be inspected
  and re-pushed rather than a half-written workspace.
- `release` shares the single-global-baseline limitation of the other release
  commands; a workspace with several independently released projects is still subject
  to ADR 0012 and issue #75.

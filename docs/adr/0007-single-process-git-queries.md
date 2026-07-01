# 0007. Single-process git queries for changed files and commits

## Status

accepted

## Context

The git adapter reads change information by shelling out to the `git` binary. `ChangedFiles` ran
`git merge-base ref HEAD` and then `git diff --name-only <base>`; `Commits` ran `git merge-base`
and then `git log <base>..HEAD`. Each command therefore spawned two git processes.

Process spawn is fixed overhead paid on every `affected`, `run`, and `version`, independent of
repository size. Combined with the base-branch detection process, a command spawned three to four
git processes where fewer would do.

The semantics must be preserved exactly, because affected detection and version cascade depend on
them (correctness over speed):

- `ChangedFiles` compares the merge-base of `ref` and `HEAD` against the working tree, so it must
  include uncommitted changes.
- `Commits` returns the commits on `HEAD` since the merge-base.

## Decision

Compute each in a single git process.

- `ChangedFiles`: `git diff --name-only --merge-base ref`. `--merge-base` makes git compute the
  merge base of `ref` and `HEAD` internally and diff it against the working tree, which is exactly
  the previous two-step result in one process.
- `Commits`: `git log ref..HEAD`. The two-dot range is the commits reachable from `HEAD` but not
  from `ref`, which equals `merge-base(ref, HEAD)..HEAD`: `ref`'s commits since the branch point
  are unreachable from `HEAD`, so excluding `ref` and excluding the merge base select the same set.

## Consequences

- The git process count for `affected`, `run`, and `version` is halved. Together with lazy
  base-branch detection, a typical invocation drops from three or four git processes to one or two.
- `git diff --merge-base` requires git 2.30 (released December 2020). The tool now depends on that
  version. This is recorded here because it is a new external constraint.
- The merge-base semantics are pinned by tests that diverge the base branch after the branch point
  and assert that only the feature's changes and commits are reported, not the base's divergent
  ones. A future change to these queries must keep those tests green.

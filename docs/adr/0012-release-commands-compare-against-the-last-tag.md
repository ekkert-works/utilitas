# 0012. Release commands compare against the last release tag

## Status

superseded by [0017](0017-versioning-mode-selects-the-release-baseline.md)

The `--since` override was removed in [0014](0014-streamline-affected-run-flag-surface.md);
`--base` is the sole override. The interim global baseline this ADR chose is superseded by
[0017](0017-versioning-mode-selects-the-release-baseline.md): the per-project baseline is now
the default under independent mode, and the global baseline is the lockstep mode.

## Context

The `version`, `tag`, and `changelog` commands compute conventional-commit bumps over a commit
range. They share the `baseRef` resolver with `affected` and `run`, which resolves to the
repository's base branch (`main` or `master`) and computes `main..HEAD`.

That baseline answers the question "what does this branch add relative to the base branch,"
which fits `affected` and `run`. For the release commands it produces an empty range whenever
HEAD sits on the base branch, which is the usual place a release is cut. Running `utilitas
version` on `main` then prints only the table header and exits 0, which reads as "no projects
are managed" even though the project is discovered and configured. The empty range, not
discovery, is the cause.

Releases are already marked with per-project git tags `<name>@<version>` (see
[ADR 0009](0009-local-per-project-release-tags.md)). The baseline that answers "what should the
next release be" is the last release, which those tags record.

The tool currently versions each project independently: every project carries its own version
and its own `<name>@<version>` tags, and there is no shared version number (issue #43 tracks
adding a fixed/lockstep mode). The versioning model decides which baseline is correct:

- Independent versioning makes a per-project baseline correct: each project's range runs from
  its own latest tag.
- Lockstep versioning makes a single global baseline correct: one release covers every project
  from one tag.

Issues #8 (a configurable tip via `--head`/`--to`) and #9 (commit-range scoping and a `--files`
override) cover related range configuration on the `affected` side. They change how the tip and
the changed-file set are chosen. This ADR changes the default base for the release commands.

## Decision

Default the commit range of the release commands (`version`, `tag`, `changelog`) to the most
recent git tag reachable from HEAD, the global baseline, computed with `git describe --tags
--abbrev=0`. When the repository has no tags, the range is the full history reachable from HEAD,
which is the initial release.

- `affected` and `run` keep the base-branch baseline through `baseRef`. They answer a different
  question and are unchanged.
- `--since` and `--base` remain explicit overrides on all three release commands. `--since` wins
  over `--base`, and both win over the tag lookup.
- The global baseline is an interim default. It matches the lockstep mode tracked by #43, and it
  is chosen now because the workspace is effectively single-project, where the global and
  per-project baselines are identical. The per-project baseline is the correct default for the
  current independent model. Adopting it is deferred to #43, where the mode split (independent to
  per-project, lockstep to global) has a natural home.

## Consequences

- `version`, `tag`, and `changelog` run on the base branch now compute the release implied by the
  commits since the last tag, so they produce output at the point a release is cut. The
  empty-output-on-`main` symptom is resolved.
- A repository with no tags computes its first release from the full history, so the initial
  `version` shows a plan instead of an empty table.
- The release baseline and the `affected`/`run` baseline are now separate concepts. A reader has
  to know that release commands compare against the last tag while `affected` and `run` compare
  against the base branch.
- `git.Commits` gains a full-history mode: an empty ref computes every commit reachable from HEAD
  rather than a range. This composes with a future configurable tip from #8: `Commits(base, head)`
  with an empty base is the full history up to `head`.
- The global baseline is incorrect for a multi-project repository with staggered releases: it uses
  the single most recent tag for every project, so a project released before that tag has its
  earlier commits omitted and is under-bumped. This does not occur while the workspace is
  single-project. Correctness for the multi-project case depends on the per-project baseline,
  which #43 introduces alongside the lockstep mode.

# 0014. Streamline the affected and run flag surface

## Status

accepted

Amends [0010](0010-opt-in-project-management-by-default.md) (renames the `--all` flag) and
[0012](0012-release-commands-compare-against-the-last-tag.md) (removes the `--since` override).

## Context

Two flags carried avoidable cost across the CLI:

- `--all` (ADR 0010) reads as "operate on every project" or "ignore the affected set", but it
  only widens discovery to projects without a `utilitas.yaml`. The name invites the wrong
  mental model. It also surfaced as a collision while scoping a project selector, where `--all`
  was the natural spelling for "run regardless of affected".
- `--base` and `--since` resolved to the same merge-base comparison ref through `baseRef`
  (`affected`, `run`) and `releaseRange` (`version`, `changelog`, `tag`). `--since` only won
  when both were given. Two flag names for one input, on five commands. The README described
  `--since` as "an explicit git ref", which `--base` already accepts.

## Decision

- Rename `--all` to `--include-unconfigured` on every command that had it (`list`, `graph`,
  `affected`, `run`, `version`, `changelog`, `tag`). The opt-in-by-default decision of ADR 0010
  is unchanged; only the flag name changes.
- Remove `--since`. `--base` is the single comparison ref for `affected` and `run` and the
  single range override for `version`, `changelog`, and `tag`. It accepts any git ref (a branch,
  tag, or commit). The last-tag default for the release commands (ADR 0012) is unchanged.

Both are breaking command-line changes, accepted at the current proof-of-concept stage.

## Consequences

- The discovery-scope flag now names what it does, and the word "all" is freed for a future
  project selector to mean "every project, regardless of the affected set".
- One comparison-ref flag to learn and document instead of two. The `--since`-wins-over-`--base`
  precedence rule is gone, and the contradiction messages for `--files`/`--staged`/`--uncommitted`
  no longer list `--since`.
- Scripts and CI passing `--all` or `--since` break and must move to `--include-unconfigured` and
  `--base`.
- ADR 0010 and 0012 still hold their surviving decisions (opt-in by default; release commands
  compare against the last tag); only the flag spellings they mention have changed.

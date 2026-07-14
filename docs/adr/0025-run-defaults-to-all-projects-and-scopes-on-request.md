# 0025. Run defaults to every project and scopes on request

## Status

accepted

Amends [0006](0006-hash-only-the-affected-closure-per-run.md): the closure narrowing now
applies to scoped runs only. Realizes the "every project regardless of the affected set"
selector that [0014](0014-streamline-affected-run-flag-surface.md) anticipated, as the default
rather than a flag.

## Context

`run` computed the affected set from a git diff against the base branch on every invocation,
even with no flag, then ran the affected subset. On a clean tree, or a branch whose changes
mapped to no project, that set was empty and `run <task>` printed a header table with no rows.
A user reads an empty table as a failure, not as "nothing to do".

The affected filter is a second gate in front of the cache, and the two answer different
questions with different definitions of "changed":

- The affected filter is git-diff based, relative to a base branch. It answers "what does my
  branch touch", which is what CI wants.
- The cache key is content-hash based, relative to the last run of that exact content. It
  answers "have I run this task on this content before", and on a hit it replays the stored
  output.

For a local `run <task>` the intended model is "run my tasks, and skip what has not changed
since I last ran it". That is what the cache already does. The affected filter sitting in front
of it is what produced the empty table, because it removed every project before the cache was
consulted.

## Decision

- With no change-scope flag, `run` operates on every managed project and lets the cache decide
  replay versus execute.
- A change-scope flag restores the affected filter, scoped to that change set: `--base`,
  `--to`, `--committed`, `--staged`, `--uncommitted`, `--files`.
- The common path no longer reads a git diff.
- The `affected` command is unchanged. It always reports the diff-based set.

## Consequences

- Bare `run <task>` over a clean tree replays every project from the cache and prints its
  stored output, instead of an empty table. A first run executes and caches; a second run over
  unchanged content shows the cached logs.
- Bare `run` gives up ADR 0006's closure narrowing: it hashes every managed project, since an
  unscoped run's closure is the whole workspace. This is inherent, because serving a cache hit
  requires the key, and the key requires hashing the files. A scoped run keeps ADR 0006's
  narrowing.
- CI that wants affected-only must pass a scope flag, for example `run test --base main`. This
  is a breaking change: existing CI running bare `run <task>` for affected-only now runs every
  project.
- An empty result set, from a scoped run that matches nothing or a workspace with no managed
  projects, prints "No projects to run." rather than a bare header.

# 0002. Transitive cache keys and affected propagation

## Status

accepted

## Context

The tool runs tasks across projects and caches their results, and it computes which projects a
change affects. Both features are only useful if they are correct: a stale cache hit or a missed
affected project produces wrong build output, which is worse than having no cache or no affected
detection at all. Correctness is a stated goal alongside speed.

The risk is treating each project in isolation. If a project's cache key covered only its own
files and command, a change to one of its dependencies would still produce a cache hit and replay
stale output. If affected detection only flagged projects whose own files changed, a dependent of
a changed project would be skipped even though its inputs effectively changed.

## Decision

Make both features transitive through the dependency graph.

- Cache key: a project's key folds in the hash of its own files, its resolved task command, and
  the cache keys of its dependencies. Because a dependency's key is part of the key, any change
  anywhere upstream changes the dependent's key. Keys are computed in topological order so each
  dependency is keyed before its dependents.
- Affected detection: a project is affected when its own files changed or when any project it
  transitively depends on is affected. Propagation runs over the reverse edges of the graph.

A failed task additionally marks its transitive dependents as skipped rather than running them
against a broken dependency.

## Consequences

- A change to an upstream project correctly invalidates the cache of, and marks as affected,
  every project that depends on it. This is verified by tests that change only an upstream project
  and assert the downstream key changes.
- Cache keys depend on reading every source file of a project and its dependencies. For a project
  rooted at the repository root, that includes nested projects' files; the hash is broader than
  strictly necessary in that case. This is acceptable for the proof of concept and can be narrowed
  later by excluding nested project roots.
- The dependency graph is the correctness backbone for caching, affected detection, versioning,
  and task ordering. A wrong edge propagates to all of them, so dependency inference and explicit
  `depends_on` resolution are validated (unknown `depends_on` is an error; cycles are rejected).

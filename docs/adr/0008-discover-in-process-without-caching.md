# 0008. Discover projects in-process on every command; do not cache discovery

## Status

accepted

## Context

Every command discovers the workspace's projects by walking the tree, concurrently since
commit `a839749`. Measured on disk-backed fixtures, discovery costs about 1 ms at 10 projects,
8 ms at 100, and 111 ms at 1000. Its output feeds graph construction, affected detection,
versioning, and cache-key computation.

The repeated walk looked like an obvious target for caching: persist the discovered list and
reuse it across commands. The risk is staleness. A cached list drifts from the filesystem when
a project is added, removed, renamed, or reconfigured, and discovery output drives
correctness-sensitive paths.

Two cache designs were built and benchmarked on a branch (issue #64, PR #65):

- A blind cache: read the persisted list as-is, refreshed only by an explicit `discover` command.
- A validated cache: tag the persisted list with a fingerprint of the discovery-relevant files
  (every manifest, `utilitas.yaml`, and `.gitignore`, tracked and untracked, hashing worktree
  contents), and reuse it only while the fingerprint matches, so it auto-invalidates on any
  change, including a brand-new project.

## Decision

Do not cache discovery. Each command discovers in-process.

## Consequences

- Full-coverage staleness detection must notice a file that appeared anywhere in the tree, which
  requires scanning the whole tree. It therefore cannot be cheaper than discovery, so a
  fully-correct cache gated on it is at least as expensive as discovering. This is a property of
  the problem, not of a particular implementation.
- The validated cache measured 4x to 18x slower than the walk it replaced: a hit cost about
  18 ms against a 1 ms walk at 10 projects, 34 ms against 8 ms at 100, and 1.76 s against 111 ms
  at 1000. Each check forks git several times, and git's untracked-file scan on a large worktree
  is slow. The baseline `BenchmarkDiscover` remains; the fingerprint and manifest-load benchmarks
  that produced these numbers were discarded with PR #65.
- A blind cache is fast, a 0.1 ms to 2 ms read, but stale, which fails the correctness
  requirement.
- The fastest correct option is therefore to discover in-process on every command. Discovery is
  cheap at the sizes that matter (1 ms to 8 ms up to 100 projects), and the residual cost at
  large scale is handled by hashing only the affected closure per run (ADR 0006), not by caching
  discovery.
- This rules out a persisted discovery manifest and a `discover` command. If discovery ever
  becomes a measured bottleneck, revisit with an in-process, partial-coverage validation (stat
  the known manifest files) that accepts a brand-new project needing an explicit refresh. That
  trade was not worth taking on speculatively.

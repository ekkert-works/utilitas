# 0022. Automatic cache eviction driven by root-config limits

## Status

accepted

## Context

The on-disk cache adapter (`internal/adapters/cache`) only ever wrote entries. It had no size
cap, no expiry, and no eviction, so it grew without bound; the README listed "no cache eviction"
as a known limitation. Issue #20 asked for configurable size and TTL limits with LRU eviction.

Several forces shaped how to add this:

- Cache correctness is already guaranteed by the transitive cache key (ADR 0002). A key matches
  only when a project's files, resolved command, and dependency keys are identical, so a replayed
  entry is never stale in a way that produces a wrong result, regardless of the entry's age.
- The tool runs as a short-lived CLI process that starts, does its work, and exits. There is no
  long-running loop in which a background eviction pass would naturally sit, and a goroutine that
  is not joined dies when the process exits.
- Evicting on every `Put` would scan the whole cache directory on a hot path, turning each write
  into an O(n) operation.
- Cleanup should not make the user wait. A run's wall-clock is dominated by task execution, so
  cleanup that overlaps execution and is joined afterward adds no perceptible latency.

## Decision

Limits are read from the root `utilitas.yaml` under a `cache` key with `max_size` and `ttl`.
`project.ReadCacheLimits` parses `max_size` as an IEC byte size (`1GiB`) and `ttl` as a Go
duration (`720h`). The key is root-only, like `global_dependencies` and `versioning`, and absent
fields default to no limit. This is a domain config change, wider than the adapter-local framing
of the issue, accepted for user configurability.

Eviction runs automatically during `run`, overlapped with task execution. The CLI starts the
prune in a goroutine before running the tasks and joins it after the summary is written, so the
prune runs while the tasks execute and the user never waits on it. It is best-effort: a prune
error is logged and never fails the run. `Put` and store construction never evict, so nothing is
deleted on a write path. The `cache prune` command applies the same eviction on demand for CI or
cron. With no `cache` limits configured, nothing is evicted and no scan runs: `PruneCache` returns
early without calling the pruner.

Overlapping the prune with the run is safe. Eviction is least-recently-used by file modification
time, and `Get` refreshes an entry's mtime on a hit, so the entries a run reads or writes are the
newest and are evicted last; only cold entries are candidates. Combined with the key guarantee,
the worst case if cleanup ever races a read is a benign re-run of one project, never a wrong
result. Writes are atomic (a temp file renamed into place), so a concurrent reader never sees a
half-written entry.

TTL is a garbage-collection heuristic, not a correctness mechanism. `Get` replays a present entry
regardless of its age and only a prune deletes. A prune removes entries past the TTL first, then
removes the oldest survivors until the total fits `max_size`. It considers only `.json` entries,
leaving in-flight temporary writes and stray files alone. The algorithm stays in the cache
adapter; the `PruneCache` use case reads the limits and calls a `CachePruner` outbound port wired
to the adapter, resolving the clock at the CLI edge so the use case stays clock-free.

## Consequences

- The cache no longer grows unbounded. Once a user sets `cache` limits, every `run` keeps the
  cache within them without the user doing anything, and `cache prune` is available for explicit
  or scheduled use.
- With no `cache` config, nothing is evicted, so no entry is deleted by surprise and unconfigured
  workspaces pay nothing.
- Cleanup adds no latency the user waits on, because it overlaps task execution. In the rare case
  where a run is near-instant and a large eviction is due, the join at the end can take the prune's
  remaining time.
- In rare cases the overlapping prune may evict an entry the same run then recomputes. Correctness
  is unaffected; the cost is one project re-running instead of replaying.
- `Get` now writes on the read path: one best-effort `os.Chtimes` per hit. A failed touch never
  turns a hit into a miss, but the read path is no longer side-effect-free.
- Sizes use IEC binary units and TTL uses Go durations, so a period is expressed in hours
  (`720h`), not days.

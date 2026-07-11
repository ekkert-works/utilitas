# 0022. Cache eviction is a manual prune driven by root-config limits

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
  long-running loop in which a background eviction pass would naturally sit.
- Evicting on every `Put` would scan the whole cache directory on a hot path, turning each write
  into an O(n) operation.
- The issue framed the work as adapter-local with no domain change. Configurability was chosen as
  the higher priority, which pulled a config key into the domain.

## Decision

Limits are read from the root `utilitas.yaml` under a `cache` key with `max_size` and `ttl`.
`project.ReadCacheLimits` parses `max_size` as an IEC byte size (`1GiB`) and `ttl` as a Go
duration (`720h`). The key is root-only, like `global_dependencies` and `versioning`, and absent
fields default to no limit. This is a domain config change, wider than the adapter-local framing
of the issue, accepted for user configurability.

Eviction is manual. A dedicated `utilitas cache prune` command applies the limits. `Put` and
store construction never evict, so nothing is deleted mid-run or on a write path.

TTL is a garbage-collection heuristic, not a correctness mechanism. `Get` replays a present entry
regardless of its age and only `prune` deletes; the cache key already guarantees a replayed
result matches its inputs.

Eviction is least-recently-used by file modification time. `Get` refreshes an entry's mtime on a
hit, so both TTL expiry and size eviction key off last use, whether that use was a read or a
write. `prune` removes entries past the TTL first, then removes the oldest survivors until the
total fits `max_size`. It considers only `.json` entries, leaving in-flight temporary writes and
stray files alone.

The eviction algorithm stays in the cache adapter. The `PruneCache` use case reads the limits and
calls a `CachePruner` outbound port wired to the adapter, resolving the clock at the CLI edge so
the use case stays clock-free.

## Consequences

- The cache no longer grows unbounded. A user opts into limits in the root config and reclaims
  space by running `cache prune`.
- With no `cache` config, prune removes nothing, so no entry is deleted by surprise.
- Eviction never happens automatically. A workspace that never runs `cache prune` keeps growing.
  Wiring prune into another command or a scheduled run is future work.
- `Get` now writes on the read path: one best-effort `os.Chtimes` per hit. A failed touch never
  turns a hit into a miss, but the read path is no longer side-effect-free.
- Sizes use IEC binary units and TTL uses Go durations, so a period is expressed in hours
  (`720h`), not days.

# 0019. check is the workspace linter and reports all cycles

## Status

accepted

Revises the command-surface note in [0018](0018-path-glob-dependency-constraints.md); the
path-glob selection decision there stands.

## Context

Cycle detection aborted `graph.Build` on the first cycle, so every command that builds the
graph stopped at one cycle and returned no graph. Untangling a monorepo meant fixing one cycle,
re-running, finding the next, and repeating. Issue #31 asked for a lint mode that reports every
cycle at once, as data.

The tool already had two workspace-checking commands. `validate` parsed every `utilitas.yaml`
strictly and built the graph, failing fast on the first problem. `check` (ADR 0018) read the
constraint rules, discovered the projects, built the graph, and listed every constraint
violation. `check` already re-did all of `validate`'s work: it strict-decodes every config
through project discovery and builds the graph, then adds constraint checking on top. `validate`
was close to a strict subset.

Placing cycle-listing on a third surface (the issue proposed `graph --check`) would have left
three overlapping ways to check a workspace, one of them a flag named like the sibling command.

"All cycles" has two readings. Enumerating every elementary cycle (Johnson's algorithm) is
complete but can grow exponentially on a dense knot of dependencies. Reporting one representative
cycle per strongly-connected component groups a tangle of mutual dependencies into a single,
bounded, actionable finding.

## Decision

`check` is the single workspace linter. It parses every `utilitas.yaml` strictly, builds the
dependency graph tolerating cycles, and reports every dependency cycle and every constraint
violation in one pass. Malformed configuration (an unknown key, a workspace-level key in a
project file, an unresolvable `depends_on`) still fails fast, since the graph cannot be reasoned
about without it; cycles and constraint violations are collected. A non-empty set of problems
exits non-zero. `--json` emits the cycles and violations as structured data.

`validate` is removed. `check` covers everything it did.

Cycles are detected as data by a new `graph.DetectCycles() [][]string`, built on Tarjan's
strongly-connected components: one representative closed cycle per non-trivial component, started
at the component's lexicographically smallest node, with the list sorted for a deterministic
order. `graph.BuildAllowingCycles` assembles the edges without the cycle abort so a caller can
enumerate cycles; the strict `graph.Build` keeps failing fast and now reports the first cycle
through the same `DetectCycles`, replacing the separate depth-first detector.

## Consequences

- Untangling a workspace is one pass: `check` lists every cycle and every violation together,
  instead of fix-one-rerun.
- One command checks a workspace. The `validate` command is gone, a breaking change for anyone
  invoking it; its coverage moved to `check`.
- A tangle of mutually-dependent projects reports as one cycle, not one line per internal loop.
  The full enumeration of elementary cycles is not available; the strongly-connected grouping is
  what a lint gate needs, and it is bounded.
- Every command that builds the graph still rejects cycles by failing fast through `Build`;
  `check` is the only surface that lists them all.

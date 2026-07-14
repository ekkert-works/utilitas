# 0006. Hash only the affected closure per run

## Status

accepted

The closure narrowing applies to scoped runs only, since
[0025](0025-run-defaults-to-all-projects-and-scopes-on-request.md) made an unscoped `run` cover
every project.

## Context

ADR 0002 makes cache keys transitive: a project's key folds in its own file hash, its resolved
command, and the keys of its dependencies. Computing a key therefore reads every source file of
the project.

The `run` command computed keys for every discovered project on every invocation, then executed
only the affected subset. So a one-project change to a large workspace still read and hashed every
file of every project. At 5000 projects (~250k files) this dominated the command, at ~168 s for a
single run, almost all of it hashing projects the run would never touch.

The constraint is the transitive key model itself: a run project's key depends on its
dependencies' keys, so the dependencies must be keyed too. Keying only the literal affected set is
not enough.

## Decision

On `run`, compute the affected set, expand it to its transitive dependency closure
(`graph.DependencyClosure`), and compute cache keys over only that closure.

A project's key depends solely on its own files, its command, and its dependencies' keys. The
closure contains every transitive dependency of the run set, so each run project's key folds in
exactly the same dependency keys it would in the full graph. The key for any project in the run
set is therefore byte-identical whether computed over the closure or over all projects; only the
untouched, non-dependency projects are skipped.

## Consequences

- Hashing scales with the affected closure, not the workspace. A local change to a few independent
  projects in a 1000-project workspace drops `run` from ~30 s to ~1 s; the residual cost is
  discovery, not hashing.
- A change that genuinely affects the whole workspace still hashes everything, which is correct:
  those projects really are in the run set's closure.
- Correctness rests on the closure being dependency-closed. An equivalence test asserts that keys
  computed over the closure match keys computed over the full graph, for diamond and deep-chain
  topologies. This is the invariant a future change must not break.
- This refines, and does not replace, ADR 0002: keys remain transitive and are still assembled in
  topological order. The change is only which projects are keyed on a given run.

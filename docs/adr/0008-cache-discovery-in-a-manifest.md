# 0008. Cache discovery in a manifest, refreshed explicitly

## Status

proposed

## Context

Discovery walks the workspace tree on every invocation of `list`, `graph`, `affected`, `run`,
`version`, and `changelog`. The walk is concurrent (ADR context in commit `a839749`), about 147 ms
warm for 1000 projects, and it produces the project set that graph construction, affected
detection, cache-key computation, and the version cascade all build on.

Two forces are in tension. Repeating the walk on every command is redundant work, and the walk is
the residual cost of `run` once hashing is scoped to the affected closure (ADR 0006). Against that,
discovery output feeds the correctness-sensitive paths above, so any cached copy that drifts from
the filesystem makes those commands compute against the wrong project set.

Three options were weighed:

- Keep scanning on every command. Correct, no new state, but the redundant walk stays.
- Validated cache: persist the list and revalidate it on each read against a cheap fingerprint of
  the manifest files (for example `git ls-files` of manifests plus a hash of the `utilitas.yaml`
  files), rescanning on a mismatch. Stays correct, at the cost of more code and a git dependency
  inside discovery.
- Blind cache: persist the list and read it as-is, refreshed only by an explicit command.

## Decision

Persist the discovered project list to `.utilitas/manifest.json` and read it as-is (a blind
cache). A new `discover` command rescans and overwrites the manifest; that is the only refresh.
`onboarding` writes the manifest as part of setup. When a command needs the manifest and none
exists, it scans once, populates the manifest, and reuses it thereafter. A missing or corrupt
manifest is treated as a miss, so the next command rebuilds it, matching the task cache adapter.

The validated-cache option was rejected for now on the YAGNI grounds that discovery is cheap
relative to the tasks `run`/`affected`/`version` go on to do, so the added machinery is not yet
worth its weight.

## Consequences

- The six read commands skip the tree walk when a manifest is present. The manifest lives under
  the gitignored `.utilitas/` directory beside the task cache, so it stays local to a checkout and
  is never shared or committed.
- The manifest goes stale silently. Adding, removing, or renaming a project, or editing a
  `utilitas.yaml` (`name`, `depends_on`, task overrides), is invisible to every read command until
  `discover` or `onboarding` reruns. `affected`, `graph`, `version`, and `run` can produce wrong
  results in that window. This is the accepted tradeoff, and it is the reason the refresh is a
  first-class command rather than an implementation detail.
- If staleness causes real problems, the validated-cache option supersedes this decision rather
  than editing it: the manifest format and the `discover` command stay, and only the read path
  gains a fingerprint check.

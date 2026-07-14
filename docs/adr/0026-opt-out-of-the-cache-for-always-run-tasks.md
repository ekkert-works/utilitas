# 0026. Opt-out of the cache for tasks that must always run

## Status

accepted

## Context

The run cache replays a project's task result whenever the transitive cache key matches (ADR
0002). A matching key means the project's files, resolved command, and dependency keys are
identical, so the replay produces the same output the task would have produced. That guarantee
holds only for a task whose output is a pure function of those inputs. A task with a side effect,
or one that reads state outside the workspace (a deploy, an end-to-end run against a live service,
a smoke check) breaks it: the inputs are unchanged, but running it again is the point. For such a
task a cache hit is wrong.

Before this change the only way to skip the cache was to pass a nil cache store, which disabled
caching for the whole run. There was no way to keep caching for most tasks while forcing one task
to run every time.

Two needs are distinct:

- A task that should always run, declared once and applied on every run.
- A one-off run where the operator wants no cache at all, without editing config.

## Decision

Add two independent opt-outs.

Per project, `utilitas.yaml` gains an `always_run` list of task names. A named task bypasses the
cache for that project: it is never replayed and its result is never stored. The field sits beside
the per-project `tasks` map and is task-name-scoped, so a project's `deploy` can always run while
its `test` still caches. `project.Project` carries the list as `AlwaysRun`, and `AlwaysRuns(task)`
reports membership.

Per run, `run` gains a `--no-cache` flag that disables the cache for the whole invocation.

Both reuse the existing no-cache path rather than adding a second one. In `task.runOne` an
always-run task nils its store (`store := req.Cache; if p.AlwaysRuns(req.Task) { store = nil }`),
so it takes the same branch a nil store already takes: no Get, no Put. The `--no-cache` flag passes
a nil store from the CLI. Skipping the write as well as the read keeps the cache free of entries
that would never be read.

The bypass is a local property of one project and one task. It does not cascade. Cache keys stay
content-based (ADR 0002), so a downstream project can still replay from the cache even when an
upstream task it depends on is always-run. An `always_run` entry naming a task other than the one
being run has no effect, and the field is not validated against the task set: an unknown name is
inert, not an error.

## Consequences

- A task with side effects can be marked once and runs on every invocation, while the rest of the
  workspace keeps replaying from the cache.
- `--no-cache` gives a per-run escape without touching config, for debugging a suspected stale
  replay or forcing a clean run.
- An always-run task writes nothing to the cache, so removing the marking later starts from a cold
  entry for that project: the first run after removal recomputes rather than replays.
- `always_run` is a per-project field, so a task that should always run across many projects must
  be listed in each project's config. A workspace-wide form was not added; the rule of three did
  not yet justify it.
- An `always_run` typo is silent: the named task never matches, so nothing is bypassed. Validation
  was left out to avoid rejecting language-default task names, which never appear in the `tasks`
  map.

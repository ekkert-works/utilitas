# 0003. Skip projects that do not define the requested task

## Status

accepted

## Context

`run <task>` operated across the affected projects, resolving each project's command for the
task and running it. Task resolution looked in the project's `tasks` map first and then fell
back to the language default. A project that resolved no command (the task was neither
configured nor a language default) was an execution error, and one error failed the whole run.

This is a poor fit for a heterogeneous monorepo where a task exists for some projects and not
others. Running `lint` across a workspace where only some projects lint, or `test` where some
projects have no tests, failed the run for every project that did not have the task. The two
ways around it were both bad: declare the task everywhere, padding the projects that lack it
with a no-op command, or never run a task that is not universal. The first spreads no-op
configuration across the repository and has to be kept in sync as scripts come and go; the
second gives up running a task across the projects that do have it.

A second force is the language defaults. For Node, `test` and `build` resolve to `npm test`
and `npm run build` by default. A project that has neither script still resolved the default
command and failed when it ran. Per-task config could override a default, but there was no way
for a project to say "I do not have this task," because a missing config entry fell through to
the default.

## Decision

Two changes to how a task is resolved and run.

- An explicit `tasks` map is the project's complete task set. The language defaults apply only
  to a project that declares no tasks of its own. A project that lists some tasks is taken at
  its word: any task not in its map is undefined for it, including a task that would otherwise
  be a language default. A project that declares an empty map (`tasks: {}`) defines no tasks at
  all.
- A project that does not define the requested task is skipped rather than run, and a skip is
  not a failure. It is reported with the status `n/a`, distinct from the `skipped` used when a
  dependency failed, and counted separately in the run summary. The run proceeds and exits zero
  when the only projects not run were ones without the task.

## Consequences

- A task can be run across a workspace where only some projects define it. The projects that
  define it run; the rest report `n/a`. This matches how a per-package task runner skips a
  package that does not declare the script.
- A project opts out of a language default by declaring the tasks it does support, or opts out
  of every task with an empty map. No no-op commands are needed to suppress a default.
- Declaring any task in a project now suppresses the language defaults for that project's other
  tasks. A project that wants both a custom task and the default ones must list the defaults
  explicitly. This is a change from the previous per-task override with fallback.
- A genuine typo in a task name is no longer an error; it is a silent `n/a` for every project.
  The run summary's `n/a` count and the per-project status are how a reader notices that a task
  ran nowhere.

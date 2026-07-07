# 0013. Strict utilitas.yaml validation

## Status

accepted

The `validate` command described below is removed by
[0019](0019-check-is-the-workspace-linter.md); the strict decoding this ADR introduces still
runs on every command that reads a config, and the workspace-wide checks moved to `check`.

## Context

`utilitas.yaml` was decoded with `yaml.Unmarshal` and no `KnownFields`, so an unknown or
misspelled key (`task` for `tasks`, `depends-on` for `depends_on`) was silently ignored. A
`depends_on` typo surfaced only later as a graph-build error, and decode failures carried no
file or field context. Silent misconfiguration is a correctness hole in a tool whose stated
goal is correctness.

The root `utilitas.yaml` is special: it is read by two paths, `project.readConfig` (project
keys: `name`, `version`, `depends_on`, `tasks`) and `project.ReadGlobalDependencies` (the
workspace-level `global_dependencies`, see ADR 0011). A root file legitimately carries both, so
it is the union of the two schemas. Strict decoding has to accept that union without a reader
rejecting the other reader's keys.

## Decision

Decode `utilitas.yaml` strictly and report problems as a typed error.

- A shared `decodeConfig` uses `yaml.NewDecoder(...).KnownFields(true)` and wraps any failure in
  `project.ConfigError{Path, Err}`, which names the file and supports `errors.As`/`Unwrap`. The
  decoder's strict-mode message is rewritten from `field X not found in type project.config` to
  `unknown field "X"` so the internal Go type does not leak.
- A single `config` struct covers both schemas, gaining a `GlobalDependencies` field, and both
  `readConfig` and `ReadGlobalDependencies` decode through it. The root union file decodes
  without either reader rejecting a valid key.
- `global_dependencies` is workspace-root-only. In a non-root config it is a `ConfigError`, not
  a silently ignored key, caught by a position check in `validateConfig`.
- `depends_on` entries must be non-empty, checked at config validation. Resolvability and cycle
  detection stay in `graph.Build`, where they already live.
- A `validate` command runs the checks across the workspace: read the root workspace config,
  discover every project (strict-decoding each config), and build the dependency graph. It fails
  fast, returning the first problem and exiting non-zero, and prints a one-line summary on
  success.

## Consequences

- Misconfiguration fails loudly with the offending file named, on any command that reads a
  config and eagerly through `utilitas validate`, instead of silently changing nothing.
- Behavior change: a config that previously parsed with a stray or misspelled key now errors.
  This is intentional and is the point of the fix; a workspace with such a key must correct it.
- The `config` struct carries a workspace-level field (`GlobalDependencies`) that only the root
  file uses. The position check keeps it from being accepted anywhere else, so the widening does
  not weaken the per-project schema.
- `validate` is fail-fast, consistent with every other command. Reporting all problems in one
  run would be friendlier for CI but needs a non-fail-fast validation pass; it is left as a
  possible future change.
- Rejected alternatives: a separate strict workspace-only struct for the root read (it would
  reject the project keys in the root union file and duplicate the schema in two places that
  must stay in sync); keeping lenient decoding (the status quo that caused the defect);
  aggregating all errors in `validate` (more code than the fix warrants, and fail-fast matches
  the rest of the tool).

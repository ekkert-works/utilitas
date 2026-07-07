# 0018. Dependency constraints select projects by path glob

## Status

accepted

The validate/check command split described below is revised by
[0019](0019-check-is-the-workspace-linter.md), which merges the two and removes `validate`. The
path-glob selection decision here stands.

## Context

The graph placed no boundary rules between projects. Any project could depend on any other,
subject only to cycle detection. Issue #28 asked for tag-based dependency constraints modeled on
Nx `depConstraints`: a `tags:` field on each project and rules that reference those tags, so a
workspace can declare that, for example, a library may not depend on an application.

A tag is a named indirection over a set of projects. The rule engine does not need tags
specifically; it needs, per rule, a way to select the source set and the target set. Three ways
to select were on the table:

- By project name. Precise, but a rule becomes a single edge rather than a policy, and the rule
  set grows with the product of projects.
- By path glob over the project's `Root`. When the repository layout encodes the architecture
  (`libs/`, `apps/`, `tools/`), the directory is the classification, with no per-project config.
  It reuses the existing `Root` field and the glob matcher already in the codebase.
- By tag. Decouples classification from location and allows several orthogonal axes, at the cost
  of a new per-project field and the discipline of tagging every project.

The tool enforces no layout convention, but path globs subsume exact names (a wildcard-free
pattern), and tags can be layered on later without changing the checking engine, since only the
selector input would change.

## Decision

Select projects by path glob over `Project.Root`, not by tags. A workspace declares
`dependency_constraints` at the top level of the root `utilitas.yaml`, valid only in the root
file like `global_dependencies` and `versioning`. Each rule sets a `source` glob and at least one
of `allow` and `deny`, both lists of globs; a rule missing its source, or with neither allow nor
deny, is a configuration error.

A pure `internal/constraints` package checks the rules. For every project whose `Root` matches a
rule's `source`, it inspects every project that source transitively reaches (its dependency
closure, excluding itself). A reached project is a violation when it matches a `deny` glob, or
when `allow` is non-empty and it matches none of the `allow` globs. Deny takes precedence within
a rule, and allow is strict: a reachable project outside a non-empty allow-list is a violation,
which is the only coherent reading for path-based allow-lists. A project matching several source
globs is checked against each matching rule.

A new `check` command runs the check over the managed projects. It prints every violation to
stdout and exits non-zero when any exist, so it is a lint gate. `validate` is unchanged: it
checks configuration well-formedness and fails fast on the first error.

The glob matcher moved from `internal/affected` to a shared `internal/glob` package so both
`affected` and `constraints` use one implementation.

## Consequences

- A workspace whose layout matches its architecture writes rules with no per-project
  configuration. `libs/** may not depend on apps/**` is one root-level rule.
- Tags are deferred. When the same project set is repeated across rules, or a classification axis
  is needed that no directory layout captures, tags can be added as an alternative selector on top
  of the same `constraints` package. This is the rule-of-three trigger, not a rewrite.
- Constraints are checked transitively, so a violation is reported at the source even when the
  offending edge is several hops away. The report names the source and the reached target; the
  intervening path is not shown, and `graph` resolves it when needed.
- The check runs over the managed (configured) projects, consistent with the rest of the tool. A
  dependency on an unmanaged project is not in the graph and is not checked.
- Boundary enforcement is a separate command from `validate`. A malformed rule surfaces when
  `check` runs, not during `validate`.

# 0001. Single-version policy for in-repo dependencies

## Status

accepted

## Context

Projects in the monorepo depend on each other. A monorepo tool has to decide how a downstream
project selects which version of an upstream project it uses. Two models are common:

- Pinned versions: each dependency records a specific upstream version, and a downstream project
  keeps using the old upstream until someone bumps the pin.
- Single-version policy: in-repo dependencies are referenced by name only and always build
  against the current source in the repo.

The driving goal for this tool is low cognitive overhead in version management. Pinned versions
create ongoing pin-bump work across every consumer on each upstream release, and they let
distinct in-repo versions of the same project coexist, which is the main source of confusion the
tool is meant to remove.

## Decision

Adopt a single-version policy for in-repo dependencies. Projects reference each other by name,
with no version pin, and always build against the current source. A version number exists only
for publishing a project to consumers outside the repository, and it is stored as a `version`
field in the project's config (`utilitas.yaml`). Conventional commits compute the next publish
version per affected project, and a bump cascades to dependents (a dependent mirrors the highest
upstream bump applied to it).

## Consequences

- "Which version of an upstream does this project use" stops being a question for in-repo
  dependencies: it is always the current source. No consumer edits a pin.
- Versions stay meaningful for external publishing without git-tag proliferation; the version is
  one diffable line in the project's config.
- A change to a widely-depended-on project rebuilds and may re-version many dependents at once.
  That is the cost of always building against head, accepted in exchange for removing pins.
- The tool does not support pinning an in-repo dependency to an older version. A project that
  genuinely needs a frozen copy of another must vendor it or be split out of the monorepo.

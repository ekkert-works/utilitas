# 0020. Java Maven and Gradle are separate languages with heuristic Gradle parsing

## Status

accepted

## Context

Issue #32 asked discovery to support more ecosystems. This change adds Java, which
has two build systems in common use: Maven, whose `pom.xml` is XML, and Gradle,
whose build files are a Groovy or Kotlin DSL.

Two forces shaped the design.

Identity and dependencies differ by build system. A Maven module is identified by
its `groupId:artifactId` coordinate, and it declares dependencies as the same
coordinate, so both sides of an edge match directly. A Gradle module records no
name of its own in its build file; sibling modules reference each other as
`project(':name')`, where the name is the module's project path, declared in the
build's `settings.gradle`. The two conventions do not interoperate, and a repository
is in practice all-Maven or all-Gradle, not a mix that cross-references.

Default task commands differ too. Maven builds with `mvn`, Gradle with `gradle`.
Dependency matching and default commands in this codebase are both keyed by
`project.Language` (`graph.go`, `task.go`). A single `java` Language would force
Maven and Gradle to share one set of default commands, so one would always be wrong,
and would put two incompatible identity schemes in one key space.

Gradle has no parser that reads identity from a module's build file alone, because
the name lives in `settings.gradle`. Resolving a Gradle module's identity requires
the build-root settings, several directories up from the module.

## Decision

Model Maven and Gradle as two separate `Language` values, `maven` and `gradle`.

- Maven: `pom.xml`, parsed with the standard library `encoding/xml`. Identity is
  `groupId:artifactId`, with `groupId` inherited from `<parent>` when the module
  omits its own. Dependencies are each direct `<dependency>` as `groupId:artifactId`.
- Gradle: `build.gradle` and `build.gradle.kts`. Identity is the module's directory
  base name, overridden by the Gradle project path when a `settings.gradle` or
  `settings.gradle.kts` includes it. In-repo dependencies are `project(':name')`
  references. A settings file threads a scope through discovery, resolving `include`
  paths and `rootProject.name`, in the same way the `.gitignore` scopes are threaded.
- Default commands: Maven `mvn -q -B compile` / `mvn -q -B test`; Gradle
  `gradle -q assemble` / `gradle -q test`.

The Gradle DSL is parsed heuristically with regular expressions rather than a real
grammar. External `group:artifact:version` coordinates are not extracted, since
inferred dependencies pointing outside the workspace are dropped anyway.

## Consequences

- Each build system gets correct default commands and correct within-system
  dependency matching. Because Maven and Gradle never cross-reference, keeping their
  identity spaces separate loses nothing.
- Each ecosystem is a self-contained type implementing an `ecosystem` interface
  that discovery drives, one file per ecosystem under `internal/project/`. The
  generic walk names no language; it iterates the registered ecosystems and
  assembles a uniform `[]Project`. An ecosystem whose identity is non-local, such
  as Gradle, additionally implements a `scoped` interface: discovery calls it as it
  descends to build a per-subtree scope, threaded like the `.gitignore` scopes,
  that carries settings-derived identities. Adding a language is a new ecosystem
  value, not a change to the walk.
- Heuristic DSL parsing has boundaries. It does not resolve `projectDir`
  relocations, `project(':x').name` renames, or multi-line `include(...)` argument
  lists. A build using those constructs falls back to the directory base name, which
  can miss an edge. Moving to a real Gradle model (for example the tooling API) would
  remove these limits at the cost of running Gradle during discovery.
- `version`, `release`, and `publish` do not handle Java. They no-op safely for an
  unrecognized language, which matches the issue's discovery-only scope. Publishing
  Java artifacts is left for a later decision.

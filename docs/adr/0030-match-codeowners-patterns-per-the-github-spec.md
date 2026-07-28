# 0030. Match CODEOWNERS patterns per the GitHub spec

## Status

accepted

## Context

`owners` supported four pattern forms: `*`, `*.ext`, a trailing-slash directory prefix, and an
anchored path. All four were anchored to the workspace root. Mid-path globs, `**`, and character
ranges were unsupported, so the same CODEOWNERS file resolved to different owners here than on
GitHub.

The spec says a CODEOWNERS file "uses a pattern that follows most of the same rules used in
gitignore files", that "the last matching pattern takes the most precedence", and that "if any line
in your CODEOWNERS file contains invalid syntax, that line will be skipped". It excludes four
gitignore forms: `!` negation, `[ ]` character ranges, `[! ]` negated ranges, and a backslash-escaped
leading `#`.

Three rules appear only in the spec's examples:

- `docs/*` matches `docs/getting-started.md` but not `docs/build-app/troubleshooting.md`. A trailing
  `*` does not descend.
- `**/logs` owns any file in a `logs` directory. A literal last segment does descend.
- A pattern with no owner leaves a path unowned.

`internal/glob` already matches paths against anchored glob patterns, with `**` spanning zero or
more segments and `path.Match` inside a segment.

## Decision

Compile each pattern into root-anchored glob patterns and match with `internal/glob`.
`splitPattern` returns the pattern's path, whether it is anchored, and whether it names a directory.
`compilePattern` turns those into the patterns to match:

| Pattern | Compiles to |
| --- | --- |
| `*` | `**/*` |
| `*.js` | `**/*.js`, `**/*.js/*/**` |
| `/docs/` | `docs/*/**` |
| `docs/*` | `docs/*` |
| `apps/` | `**/apps/*/**` |
| `**/logs` | `**/logs`, `**/logs/*/**` |

A pattern is anchored when it starts with a slash or holds one anywhere but its end. An unanchored
pattern gains a leading `**/`. A last segment of exactly `*` or `**` compiles to one pattern; any
other last segment may name a directory, so it gains a second pattern for its subtree. The `/*/**`
tail requires one segment below the directory, so `apps/` does not match a file named `apps`.

An excluded form makes the line invalid: `Parse` skips it and `Validate` reports
`unsupported-pattern`. A pattern with no owner is legal and resolves to no owners, so the
`malformed` problem kind is removed.

Shadow detection stays pairwise per 0029. `covers` is re-derived from `splitPattern`, classifying a
pattern as everything (`*`, `**`), an extension suffix (`*.ext`), a path of literal segments, or
unknown. An anchored pattern never covers an unanchored one, which still matches at other depths. An
unanchored pattern covers one whose path contains its segments as a contiguous run. An unknown
pattern covers nothing, and only an exact duplicate covers it.

### Rejected alternatives

Adopt `hmarr/codeowners`. Its matcher is correct, including `docs/*`, but unexported. Reaching it
means calling `ParseFile`, which errors on the whole file at the first bad line, while
`owners validate` reports every problem at once. `ParseFile` also brings a second owner grammar that
rejects `@org/team.name`, and the package imports `os/exec` to shell out to `git`, where this domain
reads through `fs.FS`.

Share one pattern engine with `internal/project/ignore.go`. Gitignore has negation, directory-only
matching, and per-directory scopes; CODEOWNERS has none of these and descends into a literal last
segment, which gitignore does not. One engine would need a flag per difference.

## Consequences

- `docs/` now owns `web/docs/x.md`. A file relying on the old root-anchored reading resolves to
  different owners, matching what GitHub reported for it all along.
- `*.ext` owns files under a directory named with that extension, such as `three.js/src/a.txt`.
- The `malformed` problem kind is gone. A `--json` consumer switching on it now sees
  `unsupported-pattern` for a bad pattern, and no problem for an ownerless line.
- 0029's completeness argument now rests on the coverage classification rather than the four-form
  grammar. An unknown pattern still yields "not covered", so a missed shadow stays possible and a
  false one does not.
- `matches` compiles on every call, keeping `Rule` plain data a caller can build by hand. Compiled
  patterns can be cached later without a behavior change.

# 0030. Match CODEOWNERS patterns per the GitHub spec

## Status

accepted

## Context

`owners` supported four pattern forms: `*`, `*.ext`, a trailing-slash directory prefix, and an
anchored path. Every form was anchored to the workspace root, and no form carried a mid-path
glob, a `**`, or a character range. A repository whose CODEOWNERS GitHub reads one way was
resolved another way here.

The spec states that a CODEOWNERS file "uses a pattern that follows most of the same rules used
in gitignore files", that "the last matching pattern takes the most precedence", and that "if any
line in your CODEOWNERS file contains invalid syntax, that line will be skipped". It excludes
four gitignore forms: `!` negation, `[ ]` character ranges, `[! ]` negated ranges, and escaping a
leading `#` with a backslash.

Two spec details are not derivable from the prose and come from its examples. `docs/*` matches
`docs/getting-started.md` but not `docs/build-app/troubleshooting.md`, so a trailing `*` does not
descend. `**/logs` owns any file in a `logs` directory, so a literal last segment does descend. A
line carrying a pattern and no owner appears twice in the examples, deliberately, to leave a
subdirectory unowned.

`internal/glob` already matches slash-separated paths against anchored glob patterns, with `**`
spanning zero or more segments and `path.Match` inside a segment.

## Decision

Compile each CODEOWNERS pattern into root-anchored glob patterns and match them with
`internal/glob`. `splitPattern` reduces a pattern to its path, whether it is anchored, and whether
it names a directory; `compilePattern` turns that into the patterns to match:

| Pattern | Compiles to |
| --- | --- |
| `*` | `**/*` |
| `*.js` | `**/*.js`, `**/*.js/*/**` |
| `/docs/` | `docs/*/**` |
| `docs/*` | `docs/*` |
| `apps/` | `**/apps/*/**` |
| `**/logs` | `**/logs`, `**/logs/*/**` |

A pattern is anchored when it starts with a slash or holds one anywhere but its end, so an
unanchored pattern gains a leading `**/` and matches at any depth. A last segment of exactly `*`
or `**` compiles to one pattern; any other last segment may name a directory, so it gains a
second pattern for its subtree. The `/*/**` tail requires at least one segment below the
directory, so a directory pattern does not match a file carrying the directory's name.

A pattern using an excluded form is invalid. `Parse` skips the line, so the resolver never sees
it, and `Validate` reports it as `unsupported-pattern`. A pattern with no owner is legal and
resolves to no owners, so the `malformed` problem kind is removed.

Shadow detection stays pairwise, as decided in 0029, but `covers` is re-derived from
`splitPattern`. A pattern is classified as everything (`*`, `**`), an extension suffix (`*.ext`),
a path of literal segments, or unknown. An anchored pattern never covers an unanchored one,
because the unanchored one still matches at other depths. An unanchored pattern covers a pattern
whose path contains its segments as a contiguous run. A pattern classified unknown covers nothing
and is covered by nothing but an exact duplicate.

### Rejected alternatives

Adopt `hmarr/codeowners`. Its matcher is correct, including the `docs/*` case, but it is
unexported: reaching it means calling `ParseFile`, which returns an error for the whole file on
the first bad line. `owners validate` reports every problem at once, so it needs its own line
scanner regardless. `ParseFile` also imposes a second owner grammar that rejects `@org/team.name`,
which the validator accepts, and the package pulls in `os/exec` and shells out to `git`, while the
domain here reads through `fs.FS` so tests touch no real filesystem or process.

Share one pattern engine with `internal/project/ignore.go`. That file implements gitignore, which
has negation, directory-only matching, and per-directory scopes that CODEOWNERS does not, and
lacks the descending-literal-segment rule that CODEOWNERS has. One engine serving both grammars
would carry flags for every difference.

## Consequences

- An unanchored pattern now matches at any depth, so `docs/` owns `web/docs/x.md`. A repository
  relying on the previous root-anchored reading resolves to different owners, matching what GitHub
  already reported for the same file.
- `*.ext` owns files under a directory whose name carries the extension, such as
  `three.js/src/a.txt`, which follows from the descending-literal-segment rule.
- The `malformed` problem kind is gone. A `--json` consumer that switched on it sees
  `unsupported-pattern` for a bad pattern and nothing at all for an ownerless line.
- The completeness argument in 0029 no longer rests on the old four-form grammar. It rests on the
  coverage classification instead, and an unrecognized pattern still yields a conservative "not
  covered", so the failure mode stays a missed shadow rather than a false one.
- `matches` compiles a pattern on every call, which keeps `Rule` plain data a caller can build by
  hand. If the linear scan over rules becomes a cost, the compiled patterns can be cached without
  changing behavior.

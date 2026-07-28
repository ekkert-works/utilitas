# 0029. Detect CODEOWNERS rule shadowing by pairwise pattern coverage

## Status

accepted. The grammar this argument rests on was replaced in 0030, which re-derives `covers`
and restates the completeness argument.

## Context

The `owners validate` command flags unreachable rules. Under CODEOWNERS last-match-wins
semantics, a rule is unreachable ("shadowed") when every path it matches is also matched by a
later rule, so it can never be the last match for any path.

The general form of this test is set coverage: is the set of paths a rule matches a subset of
the union of the paths matched by all later rules. Computing subset-of-union over arbitrary
glob patterns is expensive and open-ended.

The resolver constrains the problem. `owners.matches` supports a small pattern grammar:

- `*`, which matches every path.
- `*.ext`, which matches every path with a given suffix.
- a directory or anchored prefix pattern, which reduces to "the path equals X or is under X/".

Shadow detection has to agree with the resolver: a rule the validator calls unreachable must
be one that `Resolve` can never return.

## Decision

Detect shadowing by pairwise pattern coverage. A rule is shadowed when a single later rule's
pattern covers it, where `covers(outer, inner)` means every path `inner` matches is also
matched by `outer`. The `covers` predicate is derived from the same pattern classification as
`matches`, so a flagged rule is genuinely unreachable per `Resolve`. An exact-duplicate pattern
is the reflexive case (`outer == inner`).

The validator does not attempt union coverage: it never reports a rule as shadowed by a
combination of several later rules that together cover it while none covers it alone.

### Rejected alternative

Full union-coverage detection. It is unnecessary for this grammar. A rule's match set can be
fully covered by the union of later rules only if one later rule already covers it:

- `*` covers everything.
- a prefix set (paths under `X/`) is only fully covered by an equal-or-broader prefix or by `*`.
  A narrower later prefix `X/sub/` leaves `X/other` owned by the earlier rule.
- a suffix set (paths ending `.ext`) is only fully covered by a broader suffix (`.min.ext`
  covered by `.ext`) or by `*`.

Narrower or unrelated later rules always leave at least one path owned by the earlier rule, so
it is not shadowed. Pairwise coverage is therefore complete for this grammar, and union
coverage would add cost without finding a single additional case.

## Consequences

- Shadow detection is a pairwise scan over the rules, cheap for the size of a real CODEOWNERS
  file.
- The validator does not flag a rule that is only jointly covered by several later rules.
  Given the current grammar no such case exists, so this is not a missed detection today.
- If the resolver's pattern grammar grows (mid-path `*`, character classes, alternation), both
  `covers` and this completeness argument have to be revisited. A pattern kind that `covers`
  does not recognize yields a conservative "not covered", so the failure mode is a missed
  shadow, never a false one.

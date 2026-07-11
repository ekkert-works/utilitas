# 0023. Adopt stretchr/testify for test assertions

## Status

accepted

## Context

Every Go test used the standard library `testing` package with hand-written comparisons: `if
got != want { t.Errorf(...) }` for values, `reflect.DeepEqual` for slices and structs, and `if
err != nil { t.Fatalf(...) }` for error checks. That is roughly 991 assertion sites across 104
test files.

Several forces shaped the choice:

- Each site carries its own hand-written failure message, so message quality and detail drift
  across the suite, and a wrong comparison reads as an ordinary `if`.
- `reflect.DeepEqual` reports only a boolean on failure. A mismatch prints the two values with
  no diff, so debugging a failed slice or struct comparison means eyeballing two `%#v` dumps.
- The project had no assertion library. The realistic options were to stay on the standard
  library, adopt `go-cmp` (equality and diffing only), or adopt `testify` (assertions,
  comparison with diffs, and error matchers such as `ErrorIs`/`ErrorAs`/`ErrorContains`).

## Decision

Adopt `github.com/stretchr/testify` as the assertion library for all tests, using the `require`
and `assert` sub-packages.

The translation preserves each test's existing behavior:

- Fatal checks (`t.Fatalf`, `t.Fatal`) become `require.*`, which stops the test on failure.
- Non-fatal checks (`t.Errorf`, `t.Error`) become `assert.*`, which records the failure and
  continues.
- `reflect.DeepEqual(got, want)` becomes `Equal(t, want, got)`; error checks become
  `require.NoError` / `require.Error` / `require.ErrorIs` / `require.ErrorAs`; substring checks
  on error text become `ErrorContains`.

All 104 existing test files were converted, one package per commit, rather than leaving two
assertion styles coexisting. `go-cmp` was rejected because it only compares; testify also
supplies the boolean, error, and length matchers the suite needs.

Benchmarks keep `b.Fatal` inside the measured loop (`for b.Loop()` / `b.N` bodies) so an
assertion adds no per-iteration overhead; only setup and post-loop verification convert to
`require`.

testify is a test-only dependency: it is imported solely from `_test.go` files, so the
framework-free domain (ADR 0021) stays framework-free in production code. The hexagonal
boundary test (`internal/architecture/boundary_test.go`) skips `_test.go` files, so a domain
test importing testify does not trip the boundary guard.

## Consequences

- Failure output is uniform and includes a diff of the actual and expected values without each
  site hand-writing it, so a failed comparison is faster to read.
- The `require`/`assert` split is the standing convention. New tests use `require` where a
  failure should stop the test and `assert` where it should continue, and `Equal` for value and
  slice comparison.
- One direct dependency is added. Its transitive dependencies (`go-spew`, `go-difflib`, `objx`)
  enter `go.sum` at test scope; the production binary does not link testify.
- `reflect.DeepEqual` and `go-cmp` are ruled out for test equality in favor of
  `assert.Equal` / `require.Equal`.

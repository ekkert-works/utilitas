# 0016. Publish released projects to registries, and sync native manifest versions on release

## Status

accepted

## Context

Releasing stops at git. [ADR 0015](0015-single-release-command-orchestrates-version-changelog-and-tag.md)
made `release` bump each project's version in `utilitas.yaml`, write changelogs,
record one commit, tag it, and optionally push. Nothing reaches a package registry.
Issue #44 asks for publishing to npm, PyPI, and the Go module proxy.

Two forces make this a decision worth recording. Registry auth, credentials, and
network I/O are a large adapter surface. Publishing is a one-way door: a published
version cannot be reused or cleanly withdrawn. So the shape is worth settling before
implementation.

The [single-version policy](0001-single-version-policy-for-in-repo-dependencies.md)
stores a project's published version as the `version` field in `utilitas.yaml`. Each
ecosystem's own tooling reads the version from a different place: npm from
`package.json`, PyPI from `pyproject.toml`, and Go from the git tag rather than any
manifest. So the version recorded in `utilitas.yaml` and the version an ecosystem
tool would publish can disagree.

The ecosystems also differ in what "publish" means. For Go, pushing a version tag is
the publish; `proxy.golang.org` fetches on demand, so `release --push` already does
it. For npm, publishing is an active upload step (`npm publish`) that reads
`package.json`. For PyPI, it is a build followed by an upload (`python -m build`, then
`twine upload`) that reads `pyproject.toml`.

## Decision

Introduce publishing as a per-ecosystem `Publisher` port with adapters at the edge,
and close the version gap at release time. Implement the npm slice now and defer
PyPI to #83.

1. A separate `publish` command. It previews by default and applies with `--write`,
   reusing the spelling `release --write` established. It is kept separate from
   `release` so a publish, the most failure-prone and least reversible step, can be
   re-run after a partial failure without redoing the git release. It publishes each
   managed project at the version recorded in its native manifest, and
   `--include-unconfigured` mirrors the other release-family commands.

2. Per-ecosystem behavior. A Node project is published through the npm adapter, which
   runs `npm publish` in the project directory. A Go project is reported as published
   via its pushed tag; it needs no upload and no adapter, because the tag is the
   publish. A Python project is reported as not yet supported until #83 lands, so it
   is visible rather than silently dropped.

3. Native auth and native config only. Credentials stay with the ecosystem tooling
   (`.npmrc` / `NPM_TOKEN`, later `~/.pypirc` / `TWINE_*`). utilitas manages no
   credentials, which is what keeps the adapter surface small. No new `utilitas.yaml`
   fields are added; a project's publishability comes from its native manifest.

4. Version parity, closed at release. Because npm publishes `package.json`'s version,
   the shared version write-back behind `release --write` and `version --write` now
   bumps a released Node project's `package.json` to the same next version as
   `utilitas.yaml`, staged into the release commit. This keeps the canonical version
   and the native manifest in agreement, extending the single-version policy to the
   native manifest rather than replacing it. Before uploading, `publish` verifies
   parity: if a Node project's `package.json` version disagrees with a `version`
   recorded in its `utilitas.yaml`, it aborts and publishes nothing. With the release
   write-back keeping the two files in sync, this check is a safety net for manual
   edits. The `package.json` rewrite touches only the top-level `version`, preserving
   key order, indentation, and any nested `version` key such as a `scripts.version`
   lifecycle hook. A released Node project whose `package.json` has no top-level
   `version` is a misconfiguration and fails the release with a clear message.

5. Idempotency by attempt. `publish` does not pre-query the registry. It runs the
   publish and surfaces the registry's own rejection of a duplicate version. This
   keeps the adapter free of registry reads, at the cost of a noisier re-run.

## Consequences

- Publishing works for Node today, and Go is complete through the tag it already
  pushes. The `Publisher` port is in place, so PyPI is one adapter plus one manifest
  writer away (#83).
- `release` and `version` now write a second file for Node projects. A Node project's
  release commit carries `package.json` alongside `utilitas.yaml` and `CHANGELOG.md`.
- A Node project's version of record is mirrored in two files. The release write-back
  keeps them in sync, and a manual edit to one without the other is caught by the
  publish parity check.
- `publish` is a new class of outward-facing, hard-to-reverse side effect at the CLI
  edge. It is gated behind `--write` and isolated in its own command, so a git release
  never triggers a publish implicitly.
- A re-run after a partial publish re-attempts the already-published projects and
  surfaces the registry's duplicate-version error for them. This is accepted for now
  to keep the adapter free of registry reads.
- Deferred: PyPI publishing and `pyproject.toml` sync (#83), and actively warming
  `proxy.golang.org` for Go. Go modules resolve through the proxy's on-demand fetch
  without a warm-up step.

# 0029. A dynamic pyproject version has no manifest version of record

## Status

accepted

Amends [0016](0016-publish-to-registries-and-sync-native-manifest-versions.md): a Python
project whose version is dynamic is no longer failed by the release write-back or the publish
parity check.

## Context

[ADR 0016](0016-publish-to-registries-and-sync-native-manifest-versions.md) closed the version
gap by keeping a released project's native manifest in step with `utilitas.yaml`, and #83
implemented the Python side: `release --write` rewrites the `[project].version` in
`pyproject.toml`, and `publish` reads that field and checks it against the recorded version
before uploading. #83 chose "fail, mirroring npm" when the field is absent.

A Python project can declare its version as dynamic:

```toml
[project]
name = "svc"
dynamic = ["version"]
```

The version then lives in a git tag (setuptools-scm, hatch-vcs) or a source file (hatch path,
flit `__version__`, setuptools `attr:`/`file:`), not in `pyproject.toml`. Dynamic versioning is
common in Python libraries, so the "fail" stance is wrong for a real and prevalent case. It
broke the two commands in different ways:

- `release --write` / `version --write` aborted the whole release, because the pyproject
  rewrite errored with "no [project] version field".
- `publish` either aborted on the parity check (empty manifest version against a recorded
  version) or, with no recorded version, printed a cosmetically empty `published svc@` while
  `python -m build` and twine uploaded the real derived version.

The forces: detection has to be reliable, and telling setuptools-scm from flit would mean
sniffing the build backend and several tool tables. The version a dynamic build produces is not
known until the build runs, and 0016 keeps credentials and version resolution inside the
ecosystem tooling.

## Decision

Treat a dynamic `[project].version` as having no manifest version of record, detected uniformly
by `[project].dynamic` containing `"version"`. That single read sets `Project.DynamicVersion` at
discovery; no build-backend classification is attempted.

- The release write-back skips the `pyproject.toml` rewrite for a dynamic project, exactly as a
  Go project is skipped (no manifest to sync). `utilitas.yaml` is still written.
- `publish` skips the manifest read and the parity check for a dynamic project: there is no
  manifest version to reconcile.
- `publish` reports the real version by reading it back from the built wheel filename. The
  `Publisher` port returns the version it published; the pypi adapter parses it from the wheel,
  and the npm adapter echoes the version it was given. The preview, which runs before any build,
  states that the version is resolved at build.

## Consequences

- A dynamic Python project releases and publishes rather than failing. `release --push` creates
  the tag a VCS-derived scheme reads, and `publish` builds, uploads, and reports the resolved
  version.
- Detection is one array read with no false-positive surface; it does not distinguish
  VCS-derived from file-derived schemes, because both behave identically here.
- The `Publisher` port now returns the published version. The pypi adapter reads the version
  from the wheel it built rather than trusting the input, which also makes a static publish
  report the version actually uploaded.
- A dynamic project's version is no longer mirrored in `pyproject.toml`, so the manifest and
  `utilitas.yaml` can differ by design. This is the point: the manifest declares the version as
  dynamic, so there is nothing to keep in step.

# 0004. The cache key hashes tracked source, not ignored files

## Status

accepted

## Context

A project's cache key folds in a hash of its files. The hash walked every file
under the project's root with no filtering. On a large workspace this is ruinous:
a project rooted at the repository root hashes the entire tree, including a
multi-gigabyte `node_modules`, on every run, because the key is recomputed each
time to test the cache. A run that should take seconds did not finish.

`node_modules` is gitignored, and discovery already skips gitignored paths. The
contents of `node_modules` are also derived: they are produced by a package
manager from a tracked lockfile and the tracked `package.json` files. The `.git`
directory is not in `.gitignore` but git ignores it implicitly.

The alternative of hashing `node_modules` so that a dependency change busts the
cache was considered and rejected: it is what made runs hang, and it is the wrong
signal. In a workspace that hoists dependencies, the installed packages live in a
root `node_modules` that may not even be a managed project, while the file that
changes on every dependency change is the tracked lockfile.

## Decision

Hash only the files discovery would keep. Cache-key file hashing honors the same
`.gitignore` rules as discovery, including rules declared in ancestor and nested
`.gitignore` files, and always skips any `.git` directory. `node_modules` and
other gitignored build output are not part of the key.

## Consequences

- Cache keys are fast and stable: they reflect a project's tracked source, not its
  installed dependencies or build artifacts.
- A dependency change busts the cache only insofar as it changes a tracked file
  that is hashed (a `package.json`, or a lockfile in a project that is hashed). A
  change to `node_modules` alone does not bust the cache, and editing files
  directly under `node_modules` has no effect on the key.
- Folding a workspace lockfile into every project's key, so that any dependency
  change busts all caches without hashing `node_modules`, is possible future work.
- The key changed for every project when this landed, so the first run after the
  change is a cold cache.

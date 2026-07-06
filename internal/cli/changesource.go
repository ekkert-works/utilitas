package cli

import "errors"

// changeSource identifies where the affected and run commands read their
// changed-file set from. Exactly one is selected per invocation.
type changeSource int

const (
	sourceBranch      changeSource = iota // default: merge-base(base)..working-tree
	sourceCommitted                        // merge-base(base)..HEAD
	sourceStaged                           // index vs HEAD
	sourceUncommitted                      // working tree vs HEAD
	sourceFiles                            // caller-supplied list, no git
)

// changeSourceFlags are the raw command flags that select the changed-file
// source. base, since, and to configure the base-relative sources; the three
// booleans and files each select an alternative source.
type changeSourceFlags struct {
	files                          []string
	base, since, to                string
	committed, staged, uncommitted bool
}

// resolveChangeSource validates the flag combination and reports which source
// to read changed files from.
func resolveChangeSource(f changeSourceFlags) (changeSource, error) {
	if selectorCount(f) > 1 {
		return 0, errors.New("choose at most one of --files, --committed, --staged, --uncommitted")
	}
	switch {
	case len(f.files) > 0:
		return sourceFiles, nil
	case f.staged:
		return sourceStaged, nil
	case f.uncommitted:
		return sourceUncommitted, nil
	case f.committed:
		return sourceCommitted, nil
	}
	return sourceBranch, nil
}

// selectorCount reports how many alternative changed-file sources the flags
// select. Each of files, committed, staged, and uncommitted picks a distinct
// source, so more than one is contradictory.
func selectorCount(f changeSourceFlags) int {
	count := 0
	for _, selected := range []bool{len(f.files) > 0, f.committed, f.staged, f.uncommitted} {
		if selected {
			count++
		}
	}
	return count
}

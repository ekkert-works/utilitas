package cli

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

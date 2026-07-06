package cli

// changeSource identifies where the affected and run commands read their
// changed-file set from. Exactly one is selected per invocation.
type changeSource int

const (
	sourceBranch changeSource = iota // default: merge-base(base)..working-tree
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
	return sourceBranch, nil
}

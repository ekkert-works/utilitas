package cli

import (
	"errors"
	"io"
	"strings"

	"github.com/ekkert/utilitas/internal/adapters/git"
)

// changeSource identifies where the affected and run commands read their
// changed-file set from. Exactly one is selected per invocation.
type changeSource int

const (
	sourceBranch      changeSource = iota // default: merge-base(base)..working-tree
	sourceCommitted                       // merge-base(base)..HEAD
	sourceStaged                          // index vs HEAD
	sourceUncommitted                     // working tree vs HEAD
	sourceFiles                           // caller-supplied list, no git
)

// changeSourceFlags are the raw command flags that select the changed-file
// source. base and to configure the base-relative sources; the three booleans
// and files each select an alternative source.
type changeSourceFlags struct {
	files                          []string
	base, to                       string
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
		if hasBaseFlag(f) {
			return 0, errors.New("--files supplies its own list and cannot be combined with --base or --to")
		}
		return sourceFiles, nil
	case f.staged:
		if hasBaseFlag(f) {
			return 0, errors.New("--staged diffs the index against HEAD and cannot be combined with --base or --to")
		}
		return sourceStaged, nil
	case f.uncommitted:
		if hasBaseFlag(f) {
			return 0, errors.New("--uncommitted diffs the working tree against HEAD and cannot be combined with --base or --to")
		}
		return sourceUncommitted, nil
	case f.committed:
		if f.to != "" {
			return 0, errors.New("--committed compares up to HEAD and cannot be combined with --to")
		}
		return sourceCommitted, nil
	}
	return sourceBranch, nil
}

// hasBaseFlag reports whether any of the base-relative range flags is set.
func hasBaseFlag(f changeSourceFlags) bool {
	return f.base != "" || f.to != ""
}

// scopeRequested reports whether any flag narrows a run to a change set. With
// none set, run operates on every managed project and lets the cache decide
// replay versus execute, rather than diffing against a base branch.
func scopeRequested(f changeSourceFlags) bool {
	return hasBaseFlag(f) || selectorCount(f) > 0
}

// changedFiles resolves the changed-file source from the flags and returns the
// changed files for it. It is the shared edge wiring behind the affected and run
// commands, mirroring releaseCommits for the release commands.
func changedFiles(root string, f changeSourceFlags, stdin io.Reader) ([]string, error) {
	source, err := resolveChangeSource(f)
	if err != nil {
		return nil, err
	}
	switch source {
	case sourceFiles:
		return expandFileList(f.files, stdin)
	case sourceCommitted:
		ref := baseRef(f.base, func() string { return git.DetectBaseBranch(root) })
		return git.ChangedFiles(root, ref, "HEAD")
	case sourceStaged:
		return git.StagedFiles(root)
	case sourceUncommitted:
		return git.UncommittedFiles(root)
	default:
		ref := baseRef(f.base, func() string { return git.DetectBaseBranch(root) })
		return git.ChangedFiles(root, ref, f.to)
	}
}

// expandFileList returns the supplied file paths, replacing a "-" entry with the
// newline-separated paths read from stdin so callers can pipe a diff in.
func expandFileList(files []string, stdin io.Reader) ([]string, error) {
	var result []string
	for _, file := range files {
		if file != "-" {
			result = append(result, file)
			continue
		}
		fromStdin, err := readLines(stdin)
		if err != nil {
			return nil, err
		}
		result = append(result, fromStdin...)
	}
	return result, nil
}

// readLines reads r and returns its non-empty, trimmed lines.
func readLines(r io.Reader) ([]string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var lines []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines, nil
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

package cli

import (
	"os"

	"github.com/ekkert/utilitas/internal/adapters/git"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// releaseRange resolves the commit-range base for the release commands (version,
// tag, changelog). An explicit --base wins; otherwise the most recent release tag
// reachable from HEAD; and finally the empty string when the repository has no
// tags, which Commits treats as the full history for an initial release. lastTag
// is called only when no --base is given, so an explicit ref spawns no git process
// to look up a tag it would discard.
func releaseRange(base string, lastTag func() (string, bool)) string {
	if base != "" {
		return base
	}
	if tag, ok := lastTag(); ok {
		return tag
	}
	return ""
}

// releaseCommits resolves the commit range for the release commands and returns
// the commits in it. Without --base, the range starts at the most recent release
// tag, or spans the full history when the repository has no tags. It is the shared
// edge wiring behind version, tag, and changelog.
func releaseCommits(root, base string) ([]version.Commit, error) {
	var tagErr error
	lastTag := func() (string, bool) {
		tag, ok, err := git.MostRecentTag(root)
		tagErr = err
		return tag, ok
	}
	ref := releaseRange(base, lastTag)
	if tagErr != nil {
		return nil, tagErr
	}

	return commitsFrom(root, ref)
}

// commitsFrom returns the commits in the range starting at ref, converting the
// git adapter's commits into the version domain's. An empty ref is the full
// history reachable from HEAD.
func commitsFrom(root, ref string) ([]version.Commit, error) {
	gitCommits, err := git.Commits(root, ref)
	if err != nil {
		return nil, err
	}
	commits := make([]version.Commit, len(gitCommits))
	for i, c := range gitCommits {
		commits[i] = version.Commit{Subject: c.Subject, Body: c.Body, Files: c.Files}
	}
	return commits, nil
}

// resolveRelease resolves the commits behind a release for the versioning mode.
// Lockstep plans one shared version from a single range (the base or the most
// recent tag). Independent ranges each project from its own last tag, unless an
// explicit base overrides that with one shared range. It returns the shared range
// and any options that refine planning.
func resolveRelease(root, base string, mode project.VersioningMode, includeAll bool) ([]version.Commit, []usecases.ReleaseOption, error) {
	if mode == project.Lockstep {
		commits, err := releaseCommits(root, base)
		return commits, []usecases.ReleaseOption{usecases.WithLockstep()}, err
	}
	if base != "" {
		commits, err := releaseCommits(root, base)
		return commits, nil, err
	}
	byProject, err := perProjectRanges(root, includeAll)
	if err != nil {
		return nil, nil, err
	}
	return nil, []usecases.ReleaseOption{usecases.WithPerProjectRanges(byProject)}, nil
}

// perProjectRanges resolves each managed project's own commit range: from its
// most recent <name>@<version> tag reachable from HEAD, or the full history when
// it has no such tag yet.
func perProjectRanges(root string, includeAll bool) (map[string][]version.Commit, error) {
	projects, err := managedProjects(os.DirFS(root), includeAll)
	if err != nil {
		return nil, err
	}
	ranges := make(map[string][]version.Commit, len(projects))
	for _, p := range projects {
		ref, err := projectBaseline(root, p.Name)
		if err != nil {
			return nil, err
		}
		commits, err := commitsFrom(root, ref)
		if err != nil {
			return nil, err
		}
		ranges[p.Name] = commits
	}
	return ranges, nil
}

// projectBaseline returns the ref a project's range starts from: its most recent
// <name>@<version> tag, or the empty string for the full history when it has none.
func projectBaseline(root, name string) (string, error) {
	tag, ok, err := git.MostRecentProjectTag(root, name)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}
	return tag, nil
}

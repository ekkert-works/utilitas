package usecases

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// CommitSource reads the commits and release tags a release plans from. It is the
// outbound port the CLI wires to git, mirroring ReleaseEffects on the write side;
// tests pass a fake.
type CommitSource struct {
	// Commits returns the commits in the range starting at ref. An empty ref is
	// the full history reachable from HEAD.
	Commits func(ref string) ([]version.Commit, error)
	// MostRecentTag returns the most recent release tag reachable from HEAD and
	// whether one exists.
	MostRecentTag func() (string, bool, error)
	// MostRecentProjectTag returns a project's most recent <name>@<version> tag
	// and whether one exists.
	MostRecentProjectTag func(name string) (string, bool, error)
}

// resolveReleaseRanges reads the workspace's versioning mode and resolves the
// commit ranges a release plans from. Lockstep plans one shared range: the base,
// else the most recent release tag, else the full history. Independent with an
// explicit base plans that one shared range; without a base it ranges each project
// from its own most recent tag. It returns the config that steers planning and the
// shared commit range (nil for the per-project case, which carries its ranges in
// the config).
func resolveReleaseRanges(fsys fs.FS, projects []project.Project, base string, source CommitSource) (releaseConfig, []version.Commit, error) {
	mode, err := project.ReadVersioningMode(fsys)
	if err != nil {
		return releaseConfig{}, nil, err
	}
	if mode == project.Lockstep {
		commits, err := sharedRange(base, source)
		return releaseConfig{lockstep: true}, commits, err
	}
	if base != "" {
		commits, err := source.Commits(base)
		return releaseConfig{}, commits, err
	}
	byProject, err := perProjectRanges(projects, source)
	return releaseConfig{byProject: byProject}, nil, err
}

// sharedRange resolves the single commit range for a shared release: the base,
// else the most recent release tag, else the full history.
func sharedRange(base string, source CommitSource) ([]version.Commit, error) {
	ref, err := resolveBaseRef(base, source.MostRecentTag)
	if err != nil {
		return nil, err
	}
	return source.Commits(ref)
}

// resolveBaseRef returns the ref a shared release range starts from: an explicit
// base, else the most recent release tag, else the empty string for the full
// history. The tag lookup runs only without a base, so an explicit base spawns no
// git process to look up a tag it would discard.
func resolveBaseRef(base string, mostRecentTag func() (string, bool, error)) (string, error) {
	if base != "" {
		return base, nil
	}
	tag, ok, err := mostRecentTag()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}
	return tag, nil
}

// perProjectRanges resolves each project's own commit range: from its most recent
// <name>@<version> tag, or the full history when it has none.
func perProjectRanges(projects []project.Project, source CommitSource) (map[string][]version.Commit, error) {
	ranges := make(map[string][]version.Commit, len(projects))
	for _, p := range projects {
		ref, err := projectBaseline(p.Name, source.MostRecentProjectTag)
		if err != nil {
			return nil, err
		}
		commits, err := source.Commits(ref)
		if err != nil {
			return nil, err
		}
		ranges[p.Name] = commits
	}
	return ranges, nil
}

// projectBaseline returns the ref a project's range starts from: its most recent
// <name>@<version> tag, or the empty string for the full history when it has none.
func projectBaseline(name string, mostRecentProjectTag func(string) (string, bool, error)) (string, error) {
	tag, ok, err := mostRecentProjectTag(name)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}
	return tag, nil
}

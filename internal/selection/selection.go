// Package selection filters discovered projects by name glob, so a command can
// target a subset without consulting the git-affected set.
package selection

import (
	"path"

	"github.com/ekkert/utilitas/internal/project"
)

// Select returns the projects whose name matches an include glob and no exclude
// glob, preserving input order. Empty includes match every project; excludes are
// applied after includes, so an exclude removes a project an include selected.
// Matching uses path.Match semantics (*, ?, and character classes) over the
// project name; a malformed pattern returns an error.
func Select(projects []project.Project, includes, excludes []string) ([]project.Project, error) {
	selected := make([]project.Project, 0, len(projects))
	for _, p := range projects {
		match, err := matches(p.Name, includes, excludes)
		if err != nil {
			return nil, err
		}
		if match {
			selected = append(selected, p)
		}
	}
	return selected, nil
}

// matches reports whether a project name passes the filters: it matches no
// exclude glob and either matches an include glob or there are no includes.
func matches(name string, includes, excludes []string) (bool, error) {
	excluded, err := matchesAny(excludes, name)
	if err != nil {
		return false, err
	}
	if excluded {
		return false, nil
	}
	if len(includes) == 0 {
		return true, nil
	}
	return matchesAny(includes, name)
}

// matchesAny reports whether name matches any of the glob patterns. A malformed
// pattern returns an error.
func matchesAny(patterns []string, name string) (bool, error) {
	for _, pattern := range patterns {
		matched, err := path.Match(pattern, name)
		if err != nil {
			return false, err
		}
		if matched {
			return true, nil
		}
	}
	return false, nil
}

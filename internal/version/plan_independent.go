package version

import (
	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// PlanIndependent computes the independent version plan: each project's direct
// bump comes from the commits in its own range, then bumps cascade to dependents
// through the graph. commitsByProject holds each project's range keyed by name.
// Projects with no effective bump are omitted.
func PlanIndependent(projects []project.Project, g *graph.Graph, commitsByProject map[string][]Commit) ([]PlanEntry, error) {
	direct := directBumpsPerRange(projects, commitsByProject)
	effective := CascadeBumps(g, direct)
	return buildEntries(projects, effective)
}

// directBumpsPerRange returns each project's direct bump: the highest bump among
// the commits in the project's own range that changed a file it owns. A commit
// that only touches other projects does not bump this one.
func directBumpsPerRange(projects []project.Project, commitsByProject map[string][]Commit) map[string]Bump {
	index := affected.NewOwnerIndex(projects)
	direct := make(map[string]Bump)
	for _, p := range projects {
		for _, c := range commitsByProject[p.Name] {
			if !owns(index, p.Name, c.Files) {
				continue
			}
			if bump := ParseBump(c.Subject, c.Body); bump > direct[p.Name] {
				direct[p.Name] = bump
			}
		}
	}
	return direct
}

// owns reports whether the project named name owns any of the files.
func owns(index affected.OwnerIndex, name string, files []string) bool {
	for _, file := range files {
		if owner, ok := index.Owner(file); ok && owner.Name == name {
			return true
		}
	}
	return false
}

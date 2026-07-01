package version

import (
	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// defaultVersion is used when a project has no version recorded in its config.
const defaultVersion = "0.0.0"

// Commit is a commit considered for versioning: its subject and the files it changed.
type Commit struct {
	Subject string
	Files   []string
}

// PlanEntry is a single project's planned version change.
type PlanEntry struct {
	Project project.Project
	Bump    Bump
	Current string
	Next    string
}

// Plan computes the version change for each affected project. Direct bumps come
// from the conventional commits that touched a project; bumps then cascade to
// dependents. Projects with no effective bump are omitted.
func Plan(projects []project.Project, g *graph.Graph, commits []Commit) ([]PlanEntry, error) {
	effective := CascadeBumps(g, DirectBumps(projects, commits))

	var entries []PlanEntry
	for _, p := range projects {
		bump := effective[p.Name]
		if bump == None {
			continue
		}

		current := p.Version
		if current == "" {
			current = defaultVersion
		}
		next, err := Increment(current, bump)
		if err != nil {
			return nil, err
		}
		entries = append(entries, PlanEntry{Project: p, Bump: bump, Current: current, Next: next})
	}
	return entries, nil
}

// DirectBumps attributes each commit to the projects whose files it changed and
// returns the highest bump per project.
func DirectBumps(projects []project.Project, commits []Commit) map[string]Bump {
	subjects := make(map[string][]string)
	for _, c := range commits {
		for _, name := range touchedProjects(projects, c.Files) {
			subjects[name] = append(subjects[name], c.Subject)
		}
	}

	direct := make(map[string]Bump, len(subjects))
	for name, subs := range subjects {
		direct[name] = HighestBump(subs)
	}
	return direct
}

// touchedProjects returns the distinct projects that own the given files.
func touchedProjects(projects []project.Project, files []string) []string {
	index := affected.NewOwnerIndex(projects)
	seen := make(map[string]bool)
	var names []string
	for _, file := range files {
		owner, ok := index.Owner(file)
		if !ok || seen[owner.Name] {
			continue
		}
		seen[owner.Name] = true
		names = append(names, owner.Name)
	}
	return names
}

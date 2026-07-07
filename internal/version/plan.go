package version

import (
	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
)

// defaultVersion is used when a project has no version recorded in its config.
const defaultVersion = "0.0.0"

// Commit is a commit considered for versioning: its subject, body, and the files
// it changed. The body carries any BREAKING CHANGE footer.
type Commit struct {
	Subject string
	Body    string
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
	return buildEntries(projects, effective)
}

// buildEntries turns effective bumps into plan entries, incrementing each
// project's current version. Projects with no effective bump are omitted.
func buildEntries(projects []project.Project, effective map[string]Bump) ([]PlanEntry, error) {
	var entries []PlanEntry
	for _, p := range projects {
		bump := effective[p.Name]
		if bump == None {
			continue
		}

		current := currentVersion(p)
		next, err := Increment(current, bump)
		if err != nil {
			return nil, err
		}
		entries = append(entries, PlanEntry{Project: p, Bump: bump, Current: current, Next: next})
	}
	return entries, nil
}

// DirectBumps attributes each commit to the projects whose files it changed and
// returns the highest bump per project. It builds the owner index once, parses
// each commit subject once, and caches each file's owner across commits.
func DirectBumps(projects []project.Project, commits []Commit) map[string]Bump {
	index := affected.NewOwnerIndex(projects)
	owners := make(map[string]string) // file -> owning project name, "" when none

	direct := make(map[string]Bump)
	for _, c := range commits {
		bump := ParseBump(c.Subject, c.Body)
		if bump == None {
			continue
		}
		for _, name := range ownersOf(index, owners, c.Files) {
			if bump > direct[name] {
				direct[name] = bump
			}
		}
	}
	return direct
}

// ownersOf returns the distinct owning-project names for the files. Each file's
// owner is resolved once and cached in owners, so a file that recurs across
// commits is not resolved again.
func ownersOf(index affected.OwnerIndex, owners map[string]string, files []string) []string {
	seen := make(map[string]bool)
	var names []string
	for _, file := range files {
		name, cached := owners[file]
		if !cached {
			if owner, ok := index.Owner(file); ok {
				name = owner.Name
			}
			owners[file] = name
		}
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	return names
}

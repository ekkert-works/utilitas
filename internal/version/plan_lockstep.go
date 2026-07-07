package version

import "github.com/ekkert/utilitas/internal/project"

// PlanLockstep computes the lockstep version plan: every managed project moves
// together to one shared next version. The bump is the highest across all
// commits, and the base is the highest current version among the projects, so
// any version drift converges. No commit carrying a bump yields an empty plan.
func PlanLockstep(projects []project.Project, commits []Commit) ([]PlanEntry, error) {
	bump := highestBump(commits)
	if bump == None {
		return nil, nil
	}

	base, err := Highest(currentVersions(projects))
	if err != nil {
		return nil, err
	}
	next, err := Increment(base, bump)
	if err != nil {
		return nil, err
	}

	entries := make([]PlanEntry, 0, len(projects))
	for _, p := range projects {
		entries = append(entries, PlanEntry{Project: p, Bump: bump, Current: currentVersion(p), Next: next})
	}
	return entries, nil
}

// highestBump returns the largest bump across the commits, reading each commit's
// subject and body so a BREAKING CHANGE footer counts.
func highestBump(commits []Commit) Bump {
	highest := None
	for _, c := range commits {
		if bump := ParseBump(c.Subject, c.Body); bump > highest {
			highest = bump
		}
	}
	return highest
}

// currentVersions returns each project's current version, in project order.
func currentVersions(projects []project.Project) []string {
	versions := make([]string, len(projects))
	for i, p := range projects {
		versions[i] = currentVersion(p)
	}
	return versions
}

// currentVersion returns a project's recorded version, or the default when it
// has none.
func currentVersion(p project.Project) string {
	if p.Version == "" {
		return defaultVersion
	}
	return p.Version
}

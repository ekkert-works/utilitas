package version

import (
	"strings"

	"github.com/ekkert/utilitas/internal/affected"
	"github.com/ekkert/utilitas/internal/project"
)

// ProjectChangelog is a project's rendered release section.
type ProjectChangelog struct {
	Project project.Project
	Section string
}

// Changelog renders a markdown release section for each released project,
// grouping the commits that changed its files by conventional-commit type.
func Changelog(projects []project.Project, entries []PlanEntry, commits []Commit) []ProjectChangelog {
	byProject := commitsByProject(projects, commits)

	var logs []ProjectChangelog
	for _, e := range entries {
		section := renderSection(e.Next, byProject[e.Project.Name])
		logs = append(logs, ProjectChangelog{Project: e.Project, Section: section})
	}
	return logs
}

// commitsByProject groups commits under the name of each project that owns one
// of their files, so a commit touching two projects appears under both.
func commitsByProject(projects []project.Project, commits []Commit) map[string][]Commit {
	index := affected.NewOwnerIndex(projects)
	byProject := make(map[string][]Commit)
	for _, c := range commits {
		for _, name := range ownerNames(index, c.Files) {
			byProject[name] = append(byProject[name], c)
		}
	}
	return byProject
}

// ownerNames returns the distinct owning-project names for the files.
func ownerNames(index affected.OwnerIndex, files []string) []string {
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

func renderSection(nextVersion string, commits []Commit) string {
	var b strings.Builder
	b.WriteString("## " + nextVersion + "\n")
	b.WriteString("\n### Features\n")
	for _, c := range commits {
		b.WriteString("- " + describe(c.Subject) + "\n")
	}
	return b.String()
}

// describe strips the conventional-commit type prefix, leaving the description.
func describe(subject string) string {
	_, desc, found := strings.Cut(subject, ":")
	if !found {
		return subject
	}
	return strings.TrimSpace(desc)
}

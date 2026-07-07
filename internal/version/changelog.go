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
	return ChangelogByRange(projects, entries, uniformRanges(projects, commits))
}

// ChangelogByRange renders each released project's section from the commits in its
// own range, keyed by project name, so an independent release attributes only that
// project's history. A commit outside a project's range does not appear in its
// section even when the project owns the changed file.
func ChangelogByRange(projects []project.Project, entries []PlanEntry, commitsByProject map[string][]Commit) []ProjectChangelog {
	index := affected.NewOwnerIndex(projects)

	var logs []ProjectChangelog
	for _, e := range entries {
		owned := ownedCommits(index, e.Project.Name, commitsByProject[e.Project.Name])
		section := renderSection(e.Next, owned)
		logs = append(logs, ProjectChangelog{Project: e.Project, Section: section})
	}
	return logs
}

// uniformRanges maps every project to the same commit range, the shape a lockstep
// or single-range release uses.
func uniformRanges(projects []project.Project, commits []Commit) map[string][]Commit {
	ranges := make(map[string][]Commit, len(projects))
	for _, p := range projects {
		ranges[p.Name] = commits
	}
	return ranges
}

// ownedCommits returns the commits the project named name owns, in order. A commit
// that touches two projects is owned by both.
func ownedCommits(index affected.OwnerIndex, name string, commits []Commit) []Commit {
	var owned []Commit
	for _, c := range commits {
		if owns(index, name, c.Files) {
			owned = append(owned, c)
		}
	}
	return owned
}

func renderSection(nextVersion string, commits []Commit) string {
	var b strings.Builder
	b.WriteString("## " + nextVersion + "\n")

	groups := groupCommits(commits)
	if len(groups) == 0 {
		b.WriteString("\n- Dependency updates\n")
		return b.String()
	}

	for _, g := range groups {
		b.WriteString("\n### " + g.heading + "\n")
		for _, item := range g.items {
			b.WriteString("- " + item + "\n")
		}
	}
	return b.String()
}

// group is a changelog heading and the commit lines rendered under it.
type group struct {
	heading string
	items   []string
}

// groupCommits buckets commits by conventional-commit type into the fixed
// heading order Features, Bug Fixes, Performance, then Other for every other
// recognized type. Non-conventional commits are dropped.
func groupCommits(commits []Commit) []group {
	var breaking, features, fixes, perf, other []string
	for _, c := range commits {
		if ParseBump(c.Subject, c.Body) == Major {
			breaking = append(breaking, breakingNote(c))
		}
		conv, ok := parseConventional(c.Subject)
		switch {
		case !ok:
			continue
		case conv.kind == "feat":
			features = append(features, scopedDescription(conv))
		case conv.kind == "fix":
			fixes = append(fixes, scopedDescription(conv))
		case conv.kind == "perf":
			perf = append(perf, scopedDescription(conv))
		default:
			other = append(other, c.Subject)
		}
	}

	var groups []group
	groups = appendGroup(groups, "Breaking Changes", breaking)
	groups = appendGroup(groups, "Features", features)
	groups = appendGroup(groups, "Bug Fixes", fixes)
	groups = appendGroup(groups, "Performance", perf)
	groups = appendGroup(groups, "Other", other)
	return groups
}

// breakingNote renders a Breaking Changes line: the footer note when the commit
// carries one, otherwise the commit's scoped subject description.
func breakingNote(c Commit) string {
	if note, ok := breakingChangeNote(c.Body); ok {
		return note
	}
	if conv, ok := parseConventional(c.Subject); ok {
		return scopedDescription(conv)
	}
	return c.Subject
}

func appendGroup(groups []group, heading string, items []string) []group {
	if len(items) == 0 {
		return groups
	}
	return append(groups, group{heading: heading, items: items})
}

// scopedDescription renders a commit line, prefixing the scope in bold when the
// commit carries one.
func scopedDescription(conv conventional) string {
	if conv.scope == "" {
		return conv.description
	}
	return "**" + conv.scope + ":** " + conv.description
}

// conventional is the parsed shape of a conventional-commit subject.
type conventional struct {
	kind        string
	scope       string
	description string
}

// parseConventional splits a subject of the form "type(scope)!: description".
// The second return is false when the subject has no "type:" prefix.
func parseConventional(subject string) (conventional, bool) {
	prefix, description, found := strings.Cut(subject, ":")
	if !found {
		return conventional{}, false
	}

	prefix = strings.TrimSuffix(strings.TrimSpace(prefix), "!")
	kind, scope := prefix, ""
	if open := strings.Index(prefix, "("); open >= 0 && strings.HasSuffix(prefix, ")") {
		kind = prefix[:open]
		scope = prefix[open+1 : len(prefix)-1]
	}
	return conventional{
		kind:        strings.TrimSpace(kind),
		scope:       strings.TrimSpace(scope),
		description: strings.TrimSpace(description),
	}, true
}

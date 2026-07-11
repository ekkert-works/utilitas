package version_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// breakingChangelog renders the changelog for a single api project bumped to
// 2.0.0 by the given commits, returning the api section.
func breakingChangelog(commits []version.Commit) string {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Major, Current: "1.0.0", Next: "2.0.0"},
	}
	return version.Changelog(projects, entries, commits)[0].Section
}

func TestChangelogRendersFeatureCommit(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}
	commits := []version.Commit{
		{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	require.Len(t, logs, 1)
	assert.Equal(t, "api", logs[0].Project.Name)
	want := "## 1.1.0\n\n### Features\n- add health endpoint\n"
	assert.Equal(t, want, logs[0].Section)
}

func TestChangelogRendersBreakingChangesSection(t *testing.T) {
	commits := []version.Commit{
		{
			Subject: "feat: paginate lists",
			Body:    "BREAKING CHANGE: list endpoints now require a cursor.",
			Files:   []string{"api/main.go"},
		},
	}

	section := breakingChangelog(commits)

	assert.Contains(t, section, "### Breaking Changes\n- list endpoints now require a cursor.\n", "section should include the Breaking Changes footer note")
}

func TestChangelogBreakingChangesSectionAppearsFirst(t *testing.T) {
	commits := []version.Commit{
		{Subject: "feat: paginate lists", Body: "BREAKING CHANGE: cursor required.", Files: []string{"api/main.go"}},
	}

	section := breakingChangelog(commits)

	breaking := strings.Index(section, "### Breaking Changes")
	features := strings.Index(section, "### Features")
	require.GreaterOrEqual(t, breaking, 0, "expected a Breaking Changes section")
	require.GreaterOrEqual(t, features, 0, "expected a Features section")
	assert.Less(t, breaking, features, "Breaking Changes should precede Features")
}

func TestChangelogBreakingFeatAppearsInBothSections(t *testing.T) {
	commits := []version.Commit{
		{Subject: "feat: paginate lists", Body: "BREAKING CHANGE: cursor required.", Files: []string{"api/main.go"}},
	}

	section := breakingChangelog(commits)

	assert.Contains(t, section, "### Breaking Changes\n- cursor required.\n", "missing the breaking entry")
	assert.Contains(t, section, "### Features\n- paginate lists\n", "a breaking feat should still appear under Features")
}

func TestChangelogBreakingFallsBackToSubjectWithoutFooter(t *testing.T) {
	commits := []version.Commit{
		{Subject: "feat(api)!: drop legacy field", Files: []string{"api/main.go"}},
	}

	section := breakingChangelog(commits)

	assert.Contains(t, section, "### Breaking Changes\n- **api:** drop legacy field\n", "expected the scoped subject description under Breaking Changes")
}

func TestChangelogRendersScopeInline(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}
	commits := []version.Commit{
		{Subject: "feat(auth): support tokens", Files: []string{"api/auth.go"}},
		{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	want := "## 1.1.0\n\n" +
		"### Features\n- **auth:** support tokens\n- add health endpoint\n"
	assert.Equal(t, want, logs[0].Section)
}

func TestChangelogPlacesOtherTypesUnderOther(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}
	commits := []version.Commit{
		{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}},
		{Subject: "docs: document the endpoint", Files: []string{"api/README.md"}},
	}

	logs := version.Changelog(projects, entries, commits)

	want := "## 1.1.0\n\n" +
		"### Features\n- add health endpoint\n\n" +
		"### Other\n- docs: document the endpoint\n"
	assert.Equal(t, want, logs[0].Section)
}

func TestChangelogExcludesNonConventionalCommits(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}
	commits := []version.Commit{
		{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}},
		{Subject: "Merge branch 'main' into feature", Files: []string{"api/main.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	want := "## 1.1.0\n\n### Features\n- add health endpoint\n"
	assert.Equal(t, want, logs[0].Section)
}

func TestChangelogAttributesCommitsToOwningProject(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
		{Name: "web", Root: "web", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
		{Project: projects[1], Bump: version.Patch, Current: "2.0.0", Next: "2.0.1"},
	}
	commits := []version.Commit{
		{Subject: "feat: api endpoint", Files: []string{"api/main.go"}},
		{Subject: "fix: web layout", Files: []string{"web/page.tsx"}},
	}

	logs := version.Changelog(projects, entries, commits)

	sections := make(map[string]string, len(logs))
	for _, log := range logs {
		sections[log.Project.Name] = log.Section
	}
	assert.Equal(t, "## 1.1.0\n\n### Features\n- api endpoint\n", sections["api"], "api section")
	assert.Equal(t, "## 2.0.1\n\n### Bug Fixes\n- web layout\n", sections["web"], "web section")
}

func TestChangelogAttributesNestedFileToDeepestProject(t *testing.T) {
	// tools lives inside api. A file under api/tools belongs to tools, not api.
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
		{Name: "tools", Root: "api/tools", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
		{Project: projects[1], Bump: version.Minor, Current: "0.1.0", Next: "0.2.0"},
	}
	commits := []version.Commit{
		{Subject: "feat: api endpoint", Files: []string{"api/main.go"}},
		{Subject: "feat: tools generator", Files: []string{"api/tools/gen.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	sections := make(map[string]string, len(logs))
	for _, log := range logs {
		sections[log.Project.Name] = log.Section
	}
	assert.Equal(t, "## 1.1.0\n\n### Features\n- api endpoint\n", sections["api"], "api section")
	assert.Equal(t, "## 0.2.0\n\n### Features\n- tools generator\n", sections["tools"], "tools section")
}

func TestChangelogNotesDependencyOnlyReleases(t *testing.T) {
	// web is released only because api, which it depends on, was bumped. No
	// commit touched web's own files.
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
		{Name: "web", Root: "web", Language: project.Go, DependsOn: []string{"api"}},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
		{Project: projects[1], Bump: version.Minor, Current: "2.0.0", Next: "2.1.0"},
	}
	commits := []version.Commit{
		{Subject: "feat: api endpoint", Files: []string{"api/main.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	sections := make(map[string]string, len(logs))
	for _, log := range logs {
		sections[log.Project.Name] = log.Section
	}
	assert.Equal(t, "## 2.1.0\n\n- Dependency updates\n", sections["web"], "web dependency-only section")
}

func TestChangelogOmitsUnreleasedProjects(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
		{Name: "lib", Root: "lib", Language: project.Go},
	}
	// Only api has a planned release; lib is untouched.
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Patch, Current: "1.0.0", Next: "1.0.1"},
	}
	commits := []version.Commit{
		{Subject: "fix: api bug", Files: []string{"api/main.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	require.Len(t, logs, 1)
	assert.Equal(t, "api", logs[0].Project.Name, "only api should be released")
}

func TestChangelogGroupsByTypeInFixedOrder(t *testing.T) {
	projects := []project.Project{
		{Name: "api", Root: "api", Language: project.Go},
	}
	entries := []version.PlanEntry{
		{Project: projects[0], Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}
	commits := []version.Commit{
		{Subject: "perf: cache lookups", Files: []string{"api/cache.go"}},
		{Subject: "fix: handle nil request", Files: []string{"api/handler.go"}},
		{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}},
	}

	logs := version.Changelog(projects, entries, commits)

	want := "## 1.1.0\n\n" +
		"### Features\n- add health endpoint\n\n" +
		"### Bug Fixes\n- handle nil request\n\n" +
		"### Performance\n- cache lookups\n"
	assert.Equal(t, want, logs[0].Section)
}

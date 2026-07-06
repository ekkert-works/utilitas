package version_test

import (
	"strings"
	"testing"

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

	if len(logs) != 1 {
		t.Fatalf("Changelog returned %d changelogs, want 1", len(logs))
	}
	if logs[0].Project.Name != "api" {
		t.Errorf("changelog project = %q, want api", logs[0].Project.Name)
	}
	want := "## 1.1.0\n\n### Features\n- add health endpoint\n"
	if logs[0].Section != want {
		t.Errorf("section =\n%q\nwant\n%q", logs[0].Section, want)
	}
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

	if !strings.Contains(section, "### Breaking Changes\n- list endpoints now require a cursor.\n") {
		t.Errorf("section missing the Breaking Changes footer note:\n%s", section)
	}
}

func TestChangelogBreakingChangesSectionAppearsFirst(t *testing.T) {
	commits := []version.Commit{
		{Subject: "feat: paginate lists", Body: "BREAKING CHANGE: cursor required.", Files: []string{"api/main.go"}},
	}

	section := breakingChangelog(commits)

	breaking := strings.Index(section, "### Breaking Changes")
	features := strings.Index(section, "### Features")
	if breaking < 0 || features < 0 {
		t.Fatalf("expected both sections, got:\n%s", section)
	}
	if breaking > features {
		t.Errorf("Breaking Changes should precede Features:\n%s", section)
	}
}

func TestChangelogBreakingFeatAppearsInBothSections(t *testing.T) {
	commits := []version.Commit{
		{Subject: "feat: paginate lists", Body: "BREAKING CHANGE: cursor required.", Files: []string{"api/main.go"}},
	}

	section := breakingChangelog(commits)

	if !strings.Contains(section, "### Breaking Changes\n- cursor required.\n") {
		t.Errorf("missing the breaking entry:\n%s", section)
	}
	if !strings.Contains(section, "### Features\n- paginate lists\n") {
		t.Errorf("a breaking feat should still appear under Features:\n%s", section)
	}
}

func TestChangelogBreakingFallsBackToSubjectWithoutFooter(t *testing.T) {
	commits := []version.Commit{
		{Subject: "feat(api)!: drop legacy field", Files: []string{"api/main.go"}},
	}

	section := breakingChangelog(commits)

	if !strings.Contains(section, "### Breaking Changes\n- **api:** drop legacy field\n") {
		t.Errorf("expected the scoped subject description under Breaking Changes:\n%s", section)
	}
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
	if logs[0].Section != want {
		t.Errorf("section =\n%q\nwant\n%q", logs[0].Section, want)
	}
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
	if logs[0].Section != want {
		t.Errorf("section =\n%q\nwant\n%q", logs[0].Section, want)
	}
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
	if logs[0].Section != want {
		t.Errorf("section =\n%q\nwant\n%q", logs[0].Section, want)
	}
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
	if want := "## 1.1.0\n\n### Features\n- api endpoint\n"; sections["api"] != want {
		t.Errorf("api section =\n%q\nwant\n%q", sections["api"], want)
	}
	if want := "## 2.0.1\n\n### Bug Fixes\n- web layout\n"; sections["web"] != want {
		t.Errorf("web section =\n%q\nwant\n%q", sections["web"], want)
	}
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
	if want := "## 1.1.0\n\n### Features\n- api endpoint\n"; sections["api"] != want {
		t.Errorf("api section =\n%q\nwant\n%q", sections["api"], want)
	}
	if want := "## 0.2.0\n\n### Features\n- tools generator\n"; sections["tools"] != want {
		t.Errorf("tools section =\n%q\nwant\n%q", sections["tools"], want)
	}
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
	if want := "## 2.1.0\n\n- Dependency updates\n"; sections["web"] != want {
		t.Errorf("web section =\n%q\nwant\n%q", sections["web"], want)
	}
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

	if len(logs) != 1 || logs[0].Project.Name != "api" {
		t.Errorf("changelogs = %+v, want only api", logs)
	}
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
	if logs[0].Section != want {
		t.Errorf("section =\n%q\nwant\n%q", logs[0].Section, want)
	}
}

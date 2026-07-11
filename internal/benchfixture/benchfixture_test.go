package benchfixture_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/benchfixture"
	"github.com/ekkert/utilitas/internal/project"
)

func sampleSpec() benchfixture.Spec {
	return benchfixture.Spec{
		Projects:        30,
		FilesPerProject: 4,
		FileBytes:       128,
		DepsPerProject:  2,
		Gitignores:      3,
		Commits:         10,
		FilesPerCommit:  3,
	}
}

func TestProjectsHasRequestedCount(t *testing.T) {
	spec := sampleSpec()

	projects := benchfixture.Projects(spec)

	require.Len(t, projects, spec.Projects)
}

func TestProjectsMatchDiscovery(t *testing.T) {
	spec := sampleSpec()

	discovered, err := project.Discover(benchfixture.Workspace(spec))
	require.NoError(t, err)

	require.Equal(t, benchfixture.Projects(spec), discovered, "direct-built projects differ from the discovered projects")
}

func TestWorkspaceContainsRequestedSourceFiles(t *testing.T) {
	spec := sampleSpec()
	ws := benchfixture.Workspace(spec)

	got := countKeys(ws, func(name string) bool { return strings.HasSuffix(name, ".go") })
	want := spec.Projects * spec.FilesPerProject
	require.Equal(t, want, got, "workspace source-file count")
}

func TestWorkspaceContainsOneManifestPerProject(t *testing.T) {
	spec := sampleSpec()
	ws := benchfixture.Workspace(spec)

	got := countKeys(ws, func(name string) bool { return strings.HasSuffix(name, "go.mod") })
	require.Equal(t, spec.Projects, got, "workspace manifest count")
}

func TestWorkspaceContainsRequestedNumberOfGitignores(t *testing.T) {
	spec := sampleSpec()
	ws := benchfixture.Workspace(spec)

	got := countKeys(ws, func(name string) bool { return strings.HasSuffix(name, ".gitignore") })
	require.Equal(t, spec.Gitignores, got, "workspace gitignore count")
}

func TestGraphHasExpectedNumberOfEdges(t *testing.T) {
	spec := sampleSpec()

	g, err := benchfixture.Graph(spec)
	require.NoError(t, err)

	want := 0
	for i := range spec.Projects {
		want += min(spec.DepsPerProject, i)
	}

	got := 0
	for _, node := range g.Nodes() {
		got += len(g.Dependencies(node))
	}
	require.Equal(t, want, got, "graph edge count")
}

func TestCommitsMatchRequestedShape(t *testing.T) {
	spec := sampleSpec()

	commits := benchfixture.Commits(spec)

	require.Len(t, commits, spec.Commits)
	for i, c := range commits {
		require.Lenf(t, c.Files, spec.FilesPerCommit, "commit %d file count", i)
		require.NotEmptyf(t, c.Subject, "commit %d has an empty subject", i)
	}
}

func TestSpecsAreAscendingBySize(t *testing.T) {
	specs := benchfixture.Specs()

	require.GreaterOrEqual(t, len(specs), 3, "want at least 3 specs")
	for i := 1; i < len(specs); i++ {
		require.Greaterf(t, specs[i].Spec.Projects, specs[i-1].Spec.Projects, "specs not ascending in size")
	}
}

func TestDiskFSDiscoversProjects(t *testing.T) {
	spec := sampleSpec()

	projects, err := project.Discover(benchfixture.DiskFS(t, spec))
	require.NoError(t, err)

	require.Len(t, projects, spec.Projects, "projects discovered on disk")
}

func TestChangedFilesSpreadAcrossDistinctProjects(t *testing.T) {
	spec := sampleSpec()
	count := 12

	files := benchfixture.ChangedFiles(spec, count)

	require.Len(t, files, count)
	seen := map[string]bool{}
	for _, f := range files {
		require.Falsef(t, seen[f], "changed file %q is not distinct", f)
		seen[f] = true
	}
}

func TestWorkspaceIsDeterministic(t *testing.T) {
	spec := sampleSpec()

	require.Equal(t, benchfixture.Workspace(spec), benchfixture.Workspace(spec), "two builds of the same spec produced different workspaces")
}

func countKeys(ws fstest.MapFS, pred func(string) bool) int {
	count := 0
	for name := range ws {
		if pred(name) {
			count++
		}
	}
	return count
}

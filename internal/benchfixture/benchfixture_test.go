package benchfixture_test

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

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

	if len(projects) != spec.Projects {
		t.Fatalf("built %d projects, want %d", len(projects), spec.Projects)
	}
}

func TestProjectsMatchDiscovery(t *testing.T) {
	spec := sampleSpec()

	discovered, err := project.Discover(benchfixture.Workspace(spec))
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(benchfixture.Projects(spec), discovered) {
		t.Fatal("direct-built projects differ from the discovered projects")
	}
}

func TestWorkspaceContainsRequestedSourceFiles(t *testing.T) {
	spec := sampleSpec()
	ws := benchfixture.Workspace(spec)

	got := countKeys(ws, func(name string) bool { return strings.HasSuffix(name, ".go") })
	want := spec.Projects * spec.FilesPerProject
	if got != want {
		t.Fatalf("workspace has %d source files, want %d", got, want)
	}
}

func TestWorkspaceContainsOneManifestPerProject(t *testing.T) {
	spec := sampleSpec()
	ws := benchfixture.Workspace(spec)

	got := countKeys(ws, func(name string) bool { return strings.HasSuffix(name, "go.mod") })
	if got != spec.Projects {
		t.Fatalf("workspace has %d manifests, want %d", got, spec.Projects)
	}
}

func TestWorkspaceContainsRequestedNumberOfGitignores(t *testing.T) {
	spec := sampleSpec()
	ws := benchfixture.Workspace(spec)

	got := countKeys(ws, func(name string) bool { return strings.HasSuffix(name, ".gitignore") })
	if got != spec.Gitignores {
		t.Fatalf("workspace has %d gitignores, want %d", got, spec.Gitignores)
	}
}

func TestGraphHasExpectedNumberOfEdges(t *testing.T) {
	spec := sampleSpec()

	g, err := benchfixture.Graph(spec)
	if err != nil {
		t.Fatal(err)
	}

	want := 0
	for i := range spec.Projects {
		want += min(spec.DepsPerProject, i)
	}

	got := 0
	for _, node := range g.Nodes() {
		got += len(g.Dependencies(node))
	}
	if got != want {
		t.Fatalf("graph has %d edges, want %d", got, want)
	}
}

func TestCommitsMatchRequestedShape(t *testing.T) {
	spec := sampleSpec()

	commits := benchfixture.Commits(spec)

	if len(commits) != spec.Commits {
		t.Fatalf("built %d commits, want %d", len(commits), spec.Commits)
	}
	for i, c := range commits {
		if len(c.Files) != spec.FilesPerCommit {
			t.Fatalf("commit %d touches %d files, want %d", i, len(c.Files), spec.FilesPerCommit)
		}
		if c.Subject == "" {
			t.Fatalf("commit %d has an empty subject", i)
		}
	}
}

func TestSpecsAreAscendingBySize(t *testing.T) {
	specs := benchfixture.Specs()

	if len(specs) < 3 {
		t.Fatalf("want at least 3 specs, got %d", len(specs))
	}
	for i := 1; i < len(specs); i++ {
		if specs[i].Spec.Projects <= specs[i-1].Spec.Projects {
			t.Fatalf("specs not ascending in size: %d then %d", specs[i-1].Spec.Projects, specs[i].Spec.Projects)
		}
	}
}

func TestDiskFSDiscoversProjects(t *testing.T) {
	spec := sampleSpec()

	projects, err := project.Discover(benchfixture.DiskFS(t, spec))
	if err != nil {
		t.Fatal(err)
	}

	if len(projects) != spec.Projects {
		t.Fatalf("discovered %d projects on disk, want %d", len(projects), spec.Projects)
	}
}

func TestChangedFilesSpreadAcrossDistinctProjects(t *testing.T) {
	spec := sampleSpec()
	count := 12

	files := benchfixture.ChangedFiles(spec, count)

	if len(files) != count {
		t.Fatalf("got %d changed files, want %d", len(files), count)
	}
	seen := map[string]bool{}
	for _, f := range files {
		if seen[f] {
			t.Fatalf("changed file %q is not distinct", f)
		}
		seen[f] = true
	}
}

func TestWorkspaceIsDeterministic(t *testing.T) {
	spec := sampleSpec()

	if !reflect.DeepEqual(benchfixture.Workspace(spec), benchfixture.Workspace(spec)) {
		t.Fatal("two builds of the same spec produced different workspaces")
	}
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

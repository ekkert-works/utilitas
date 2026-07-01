// Package benchfixture builds deterministic synthetic workspaces for the
// benchmarks. It is imported only by test files, so it never enters the binary.
package benchfixture

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// Spec describes the shape of a synthetic workspace. The same spec always
// produces the same workspace, so a benchmark's input is reproducible.
type Spec struct {
	// Projects is the number of projects the workspace contains.
	Projects int
	// FilesPerProject is the number of source files under each project.
	FilesPerProject int
	// FileBytes is the minimum size of each source file.
	FileBytes int
	// DepsPerProject is the number of manifest edges each project declares to
	// earlier-indexed projects, which keeps the graph acyclic.
	DepsPerProject int
	// Gitignores is the number of .gitignore files placed, the workspace root
	// first and then successive project roots.
	Gitignores int
	// Commits is the number of synthetic commits.
	Commits int
	// FilesPerCommit is the number of files each commit changes.
	FilesPerCommit int
}

// NamedSpec is a spec labelled for a benchmark sub-run.
type NamedSpec struct {
	Name string
	Spec Spec
}

// scaleEnvVar, when set to "xl", adds the 5000-project target size to Specs.
const scaleEnvVar = "UTILITAS_BENCH_SCALE"

// Specs returns the standard benchmark sizes, smallest first. Routine bench
// runs cover 10 to 1000 projects; setting UTILITAS_BENCH_SCALE=xl adds the
// 5000-project / 250k-file target, which is heavy enough to gate behind opt-in.
func Specs() []NamedSpec {
	specs := []NamedSpec{
		{"projects=10", sizedSpec(10)},
		{"projects=100", sizedSpec(100)},
		{"projects=1000", sizedSpec(1000)},
	}
	if os.Getenv(scaleEnvVar) == "xl" {
		specs = append(specs, NamedSpec{"projects=5000", sizedSpec(5000)})
	}
	return specs
}

// sizedSpec is the standard spec at a given project count. FilesPerProject is
// 50, so 5000 projects yields ~250k files.
func sizedSpec(projects int) Spec {
	return Spec{
		Projects:        projects,
		FilesPerProject: 50,
		FileBytes:       256,
		DepsPerProject:  3,
		Gitignores:      max(projects/20, 1),
		Commits:         200,
		FilesPerCommit:  5,
	}
}

// Workspace builds the synthetic filesystem content for the spec. It backs the
// on-disk fixtures via Materialize; the fs-free benchmarks use Projects.
func Workspace(spec Spec) fstest.MapFS {
	ws := fstest.MapFS{}
	if spec.Gitignores > 0 {
		ws[".gitignore"] = file("node_modules/\ndist/\n")
	}
	for i := range spec.Projects {
		root := projectRoot(i)
		ws[root+"/go.mod"] = file(goMod(i, spec.DepsPerProject))
		for f := range spec.FilesPerProject {
			ws[fmt.Sprintf("%s/src%03d.go", root, f)] = file(sourceContent(i, f, spec.FileBytes))
		}
		if i < spec.Gitignores-1 {
			ws[root+"/.gitignore"] = file("tmp/\n")
		}
	}
	return ws
}

// Materialize writes the workspace to dir, creating parent directories. Backing
// the scaling benchmarks with a real on-disk tree gives O(1) directory reads and
// real syscall cost, unlike an in-memory MapFS whose ReadDir is linear in the
// map size and so makes any walk quadratic.
func Materialize(dir string, ws fstest.MapFS) error {
	for name, entry := range ws {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, entry.Data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// DiskFS materializes the spec's workspace under a temporary directory managed
// by tb and returns an fs.FS over it, the real-disk backing for fs benchmarks.
func DiskFS(tb testing.TB, spec Spec) fs.FS {
	tb.Helper()
	dir := tb.TempDir()
	if err := Materialize(dir, Workspace(spec)); err != nil {
		tb.Fatal(err)
	}
	return os.DirFS(dir)
}

// Projects builds the projects for the spec directly, matching what Discover
// would find in the workspace but without walking it. TestProjectsMatchDiscovery
// pins the two to stay equal, so the fs-free benchmarks take a faithful input.
func Projects(spec Spec) []project.Project {
	projects := make([]project.Project, spec.Projects)
	for i := range spec.Projects {
		projects[i] = project.Project{
			Name:         modulePath(i),
			Language:     project.Go,
			Root:         projectRoot(i),
			ManifestName: modulePath(i),
			ManifestDeps: depsFor(i, spec.DepsPerProject),
		}
	}
	return projects
}

// Graph builds the dependency graph over the spec's projects.
func Graph(spec Spec) (*graph.Graph, error) {
	return graph.Build(Projects(spec))
}

// Commits builds the synthetic commit history, cycling through conventional
// commit types and spreading each commit's files across projects.
func Commits(spec Spec) []version.Commit {
	formats := []string{"feat: add %d", "fix: repair %d", "chore: tidy %d", "feat!: break %d"}
	projects := max(spec.Projects, 1)

	commits := make([]version.Commit, spec.Commits)
	for c := range spec.Commits {
		files := make([]string, spec.FilesPerCommit)
		for j := range spec.FilesPerCommit {
			owner := (c*spec.FilesPerCommit + j) % projects
			files[j] = projectRoot(owner) + "/src000.go"
		}
		commits[c] = version.Commit{
			Subject: fmt.Sprintf(formats[c%len(formats)], c),
			Files:   files,
		}
	}
	return commits
}

// ChangedFiles returns count changed-file paths spread across distinct
// projects, cycling back to the first project if count exceeds the project
// count. Each path is a real source file in the workspace.
func ChangedFiles(spec Spec, count int) []string {
	projects := max(spec.Projects, 1)
	files := make([]string, count)
	for i := range count {
		files[i] = projectRoot(i%projects) + "/src000.go"
	}
	return files
}

// projectRoot shards projects under group directories so no single directory
// holds thousands of entries, which keeps the tree shape realistic.
func projectRoot(i int) string {
	return fmt.Sprintf("svc%03d/proj%05d", i/100, i)
}

// modulePath is a project's Go module path, its ecosystem identity.
func modulePath(i int) string {
	return fmt.Sprintf("example.com/proj%05d", i)
}

// depsFor lists the module paths a project requires: the given number of
// earlier-indexed projects, which keeps the graph acyclic.
func depsFor(i, deps int) []string {
	var out []string
	for j := 1; j <= deps && i-j >= 0; j++ {
		out = append(out, modulePath(i-j))
	}
	return out
}

// goMod builds a go.mod that requires the given number of earlier projects.
func goMod(i, deps int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "module %s\n\ngo 1.26\n", modulePath(i))
	for _, dep := range depsFor(i, deps) {
		fmt.Fprintf(&b, "\nrequire %s v0.0.0\n", dep)
	}
	return b.String()
}

// sourceContent builds file content of at least size bytes that varies by
// project and file index, so files are distinct rather than identical.
func sourceContent(i, f, size int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// project %d file %d\n", i, f)
	for b.Len() < size {
		fmt.Fprintf(&b, "const line%d = %d\n", b.Len(), i*7+f)
	}
	return b.String()
}

func file(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

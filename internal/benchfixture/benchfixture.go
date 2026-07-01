// Package benchfixture builds deterministic synthetic workspaces for the
// benchmarks. It is imported only by test files, so it never enters the binary.
package benchfixture

import (
	"fmt"
	"strings"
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

// Workspace builds the synthetic filesystem for the spec.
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

// Projects discovers the projects in the spec's workspace.
func Projects(spec Spec) ([]project.Project, error) {
	return project.Discover(Workspace(spec))
}

// Graph builds the dependency graph over the spec's projects.
func Graph(spec Spec) (*graph.Graph, error) {
	projects, err := Projects(spec)
	if err != nil {
		return nil, err
	}
	return graph.Build(projects)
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

// projectRoot shards projects under group directories so no single directory
// holds thousands of entries, which keeps the tree shape realistic.
func projectRoot(i int) string {
	return fmt.Sprintf("svc%03d/proj%05d", i/100, i)
}

// modulePath is a project's Go module path, its ecosystem identity.
func modulePath(i int) string {
	return fmt.Sprintf("example.com/proj%05d", i)
}

// goMod builds a go.mod that requires the given number of earlier projects.
func goMod(i, deps int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "module %s\n\ngo 1.26\n", modulePath(i))
	for j := 1; j <= deps && i-j >= 0; j++ {
		fmt.Fprintf(&b, "\nrequire %s v0.0.0\n", modulePath(i-j))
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

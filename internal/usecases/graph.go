package usecases

import (
	"fmt"
	"io/fs"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

// BuildGraph discovers the managed projects and builds their dependency graph. By
// default only opted-in projects are considered; includeAll considers every
// discovered project.
func BuildGraph(fsys fs.FS, includeAll bool) (*graph.Graph, error) {
	projects, err := ListProjects(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	return graph.Build(projects)
}

// ProjectDetail is the introspection result for a single project: its facts and
// the commands that run its tasks.
type ProjectDetail struct {
	Name     string
	Language project.Language
	Root     string
	Tasks    map[string]string
}

// ShowProject discovers the managed projects and returns the named project's
// facts. It errors when no managed project has that name. By default only opted-in
// projects are considered; includeAll considers every discovered project.
func ShowProject(fsys fs.FS, name string, includeAll bool) (ProjectDetail, error) {
	projects, err := ListProjects(fsys, includeAll)
	if err != nil {
		return ProjectDetail{}, err
	}
	target, ok := findProject(projects, name)
	if !ok {
		return ProjectDetail{}, fmt.Errorf("unknown project %q", name)
	}
	return ProjectDetail{
		Name:     target.Name,
		Language: target.Language,
		Root:     target.Root,
		Tasks:    task.ResolvedCommands(target),
	}, nil
}

// findProject returns the project with the given name, or false when none has it.
func findProject(projects []project.Project, name string) (project.Project, bool) {
	for _, p := range projects {
		if p.Name == name {
			return p, true
		}
	}
	return project.Project{}, false
}

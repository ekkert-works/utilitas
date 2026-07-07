package task_test

import (
	"context"
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

func TestResolvesLanguageDefaultCommand(t *testing.T) {
	p := project.Project{Language: project.Go}

	cmd, ok := task.ResolveCommand(p, "test")
	if !ok || cmd != "go test ./..." {
		t.Errorf("ResolveCommand(go, test) = (%q, %v), want (%q, true)", cmd, ok, "go test ./...")
	}
}

func TestResolvesMavenDefaultCommands(t *testing.T) {
	p := project.Project{Language: project.Maven}

	build, buildOK := task.ResolveCommand(p, "build")
	if !buildOK || build != "mvn -q -B compile" {
		t.Errorf("ResolveCommand(maven, build) = (%q, %v), want (%q, true)", build, buildOK, "mvn -q -B compile")
	}

	test, testOK := task.ResolveCommand(p, "test")
	if !testOK || test != "mvn -q -B test" {
		t.Errorf("ResolveCommand(maven, test) = (%q, %v), want (%q, true)", test, testOK, "mvn -q -B test")
	}
}

func TestResolvesGradleDefaultCommands(t *testing.T) {
	p := project.Project{Language: project.Gradle}

	build, buildOK := task.ResolveCommand(p, "build")
	if !buildOK || build != "gradle -q assemble" {
		t.Errorf("ResolveCommand(gradle, build) = (%q, %v), want (%q, true)", build, buildOK, "gradle -q assemble")
	}

	test, testOK := task.ResolveCommand(p, "test")
	if !testOK || test != "gradle -q test" {
		t.Errorf("ResolveCommand(gradle, test) = (%q, %v), want (%q, true)", test, testOK, "gradle -q test")
	}
}

func TestConfigCommandOverridesDefault(t *testing.T) {
	p := project.Project{
		Language: project.Go,
		Tasks:    map[string]string{"test": "go test -race ./..."},
	}

	cmd, ok := task.ResolveCommand(p, "test")
	if !ok || cmd != "go test -race ./..." {
		t.Errorf("ResolveCommand(override) = (%q, %v), want the override", cmd, ok)
	}
}

func TestUnknownTaskIsNotResolved(t *testing.T) {
	p := project.Project{Language: project.Go}

	if _, ok := task.ResolveCommand(p, "deploy"); ok {
		t.Error("ResolveCommand resolved an unknown task")
	}
}

func TestProjectWithoutTasksUsesLanguageDefaults(t *testing.T) {
	p := project.Project{Language: project.Node}

	cmd, ok := task.ResolveCommand(p, "test")
	if !ok || cmd != "npm test" {
		t.Errorf("ResolveCommand(node, test) = (%q, %v), want (%q, true)", cmd, ok, "npm test")
	}
}

func TestExplicitTasksMapReplacesLanguageDefaults(t *testing.T) {
	p := project.Project{
		Language: project.Node,
		Tasks:    map[string]string{"lint": "npm run lint"},
	}

	if _, ok := task.ResolveCommand(p, "test"); ok {
		t.Error("ResolveCommand fell back to the language default for a project with an explicit tasks map")
	}
}

type fakeRunner struct {
	gotWorkdir string
	gotCommand string
	result     task.Result
}

func (f *fakeRunner) Run(_ context.Context, workdir, command string) (task.Result, error) {
	f.gotWorkdir = workdir
	f.gotCommand = command
	return f.result, nil
}

func TestRunProjectTaskResolvesCommandAndRunsInRoot(t *testing.T) {
	runner := &fakeRunner{result: task.Result{ExitCode: 0, Output: "ok"}}
	p := project.Project{Name: "api", Root: "services/api", Language: project.Go}

	res, err := task.RunProjectTask(context.Background(), runner, p, "test", nil)
	if err != nil {
		t.Fatalf("RunProjectTask: %v", err)
	}
	if runner.gotCommand != "go test ./..." {
		t.Errorf("ran command %q, want the resolved default", runner.gotCommand)
	}
	if runner.gotWorkdir != "services/api" {
		t.Errorf("ran in %q, want the project root", runner.gotWorkdir)
	}
	if res.Output != "ok" {
		t.Errorf("result output = %q, want it passed through", res.Output)
	}
}

func TestRunProjectTaskErrorsOnUnknownTask(t *testing.T) {
	runner := &fakeRunner{}
	p := project.Project{Name: "api", Language: project.Go}

	if _, err := task.RunProjectTask(context.Background(), runner, p, "deploy", nil); err == nil {
		t.Error("expected an error for an unknown task")
	}
}

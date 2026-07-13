package task_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

func TestResolvesLanguageDefaultCommand(t *testing.T) {
	p := project.Project{Language: project.Go}

	cmd, ok := task.ResolveCommand(p, "test")
	assert.True(t, ok, "the test task should resolve for a Go project")
	assert.Equal(t, "go test ./...", cmd)
}

func TestResolvesMavenDefaultCommands(t *testing.T) {
	p := project.Project{Language: project.Maven}

	build, buildOK := task.ResolveCommand(p, "build")
	assert.True(t, buildOK, "the build task should resolve for a Maven project")
	assert.Equal(t, "mvn -q -B compile", build)

	test, testOK := task.ResolveCommand(p, "test")
	assert.True(t, testOK, "the test task should resolve for a Maven project")
	assert.Equal(t, "mvn -q -B test", test)
}

func TestResolvesGradleDefaultCommands(t *testing.T) {
	p := project.Project{Language: project.Gradle}

	build, buildOK := task.ResolveCommand(p, "build")
	assert.True(t, buildOK, "the build task should resolve for a Gradle project")
	assert.Equal(t, "gradle -q assemble", build)

	test, testOK := task.ResolveCommand(p, "test")
	assert.True(t, testOK, "the test task should resolve for a Gradle project")
	assert.Equal(t, "gradle -q test", test)
}

func TestConfigCommandOverridesDefault(t *testing.T) {
	p := project.Project{
		Language: project.Go,
		Tasks:    map[string]string{"test": "go test -race ./..."},
	}

	cmd, ok := task.ResolveCommand(p, "test")
	assert.True(t, ok, "the overridden test task should resolve")
	assert.Equal(t, "go test -race ./...", cmd, "the config override should win over the default")
}

func TestUnknownTaskIsNotResolved(t *testing.T) {
	p := project.Project{Language: project.Go}

	_, ok := task.ResolveCommand(p, "deploy")
	assert.False(t, ok, "ResolveCommand resolved an unknown task")
}

func TestProjectWithoutTasksUsesLanguageDefaults(t *testing.T) {
	p := project.Project{Language: project.Node}

	cmd, ok := task.ResolveCommand(p, "test")
	assert.True(t, ok, "the test task should resolve for a Node project")
	assert.Equal(t, "npm test", cmd)
}

func TestExplicitTasksMapReplacesLanguageDefaults(t *testing.T) {
	p := project.Project{
		Language: project.Node,
		Tasks:    map[string]string{"lint": "npm run lint"},
	}

	_, ok := task.ResolveCommand(p, "test")
	assert.False(t, ok, "ResolveCommand fell back to the language default for a project with an explicit tasks map")
}

func TestResolvedCommandsFallsBackToLanguageDefaults(t *testing.T) {
	p := project.Project{Language: project.Go}

	got := task.ResolvedCommands(p)

	want := map[string]string{"build": "go build ./...", "test": "go test ./..."}
	assert.Equal(t, want, got)
}

func TestResolvedCommandsUsesDeclaredTasks(t *testing.T) {
	p := project.Project{
		Language: project.Node,
		Tasks:    map[string]string{"lint": "npm run lint"},
	}

	got := task.ResolvedCommands(p)

	// A declared tasks map is the project's complete set; language defaults drop.
	want := map[string]string{"lint": "npm run lint"}
	assert.Equal(t, want, got)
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
	require.NoError(t, err)
	assert.Equal(t, "go test ./...", runner.gotCommand, "should run the resolved default command")
	assert.Equal(t, "services/api", runner.gotWorkdir, "should run in the project root")
	assert.Equal(t, "ok", res.Output, "result output should pass through")
}

func TestRunProjectTaskErrorsOnUnknownTask(t *testing.T) {
	runner := &fakeRunner{}
	p := project.Project{Name: "api", Language: project.Go}

	_, err := task.RunProjectTask(context.Background(), runner, p, "deploy", nil)
	assert.Error(t, err, "expected an error for an unknown task")
}

package bootstrap_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/bootstrap"
)

func actionFor(t *testing.T, actions []bootstrap.Action, path string) bootstrap.Action {
	t.Helper()
	for _, a := range actions {
		if a.Path == path {
			return a
		}
	}
	require.Failf(t, "action not found", "no action for path %q in %+v", path, actions)
	return bootstrap.Action{}
}

func TestPlanRepoScaffoldsRootFiles(t *testing.T) {
	actions, err := bootstrap.PlanRepo(fstest.MapFS{}, "myrepo", "1.26.4")
	require.NoError(t, err)

	for _, path := range []string{"myrepo/go.work", "myrepo/utilitas.yaml", "myrepo/.gitignore", "myrepo/README.md"} {
		assert.Truef(t, actionFor(t, actions, path).Pending, "%s should be pending on a fresh repo", path)
	}

	assert.Contains(t, actionFor(t, actions, "myrepo/go.work").Content, "go 1.26.4", "go.work should carry the Go version")
	assert.Contains(t, actionFor(t, actions, "myrepo/.gitignore").Content, ".utilitas/", "gitignore should ignore the cache dir")
	assert.Contains(t, actionFor(t, actions, "myrepo/README.md").Content, "myrepo", "README should name the repo")
}

func TestPlanRepoSkipsExistingRootFile(t *testing.T) {
	fsys := fstest.MapFS{
		"myrepo/README.md": &fstest.MapFile{Data: []byte("# keep me\n")},
	}

	actions, err := bootstrap.PlanRepo(fsys, "myrepo", "1.26.4")
	require.NoError(t, err)

	assert.False(t, actionFor(t, actions, "myrepo/README.md").Pending, "an existing root file should be skipped, not overwritten")
	assert.True(t, actionFor(t, actions, "myrepo/go.work").Pending, "an absent root file should still be pending")
}

func TestPlanRepoRejectsNameWithPathSeparator(t *testing.T) {
	_, err := bootstrap.PlanRepo(fstest.MapFS{}, "nested/repo", "1.26.4")
	require.Error(t, err, "a repo name with a path separator should be rejected")
	assert.Contains(t, err.Error(), "nested/repo")
}

func TestPlanAppScaffoldsHexagonalSkeleton(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	for _, path := range []string{
		"payments/go.mod",
		"payments/cmd/payments/main.go",
		"payments/internal/greet/greet.go",
		"payments/internal/greet/greet_test.go",
		"payments/internal/adapters/adapters.go",
		"payments/internal/architecture/boundary_test.go",
		"payments/utilitas.yaml",
	} {
		assert.Truef(t, actionFor(t, actions, path).Pending, "%s should be pending on a fresh app", path)
	}

	goMod := actionFor(t, actions, "payments/go.mod").Content
	assert.Contains(t, goMod, "module github.com/org/repo/payments", "go.mod should carry the module path")
	assert.Contains(t, goMod, "go 1.26.4", "go.mod should carry the Go version")
	assert.Contains(t, actionFor(t, actions, "payments/cmd/payments/main.go").Content, "package main")
	assert.Contains(t, actionFor(t, actions, "payments/utilitas.yaml").Content, "name: payments")
}

func TestPlanAppScaffoldsTheExampleSlice(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	slice := actionFor(t, actions, "payments/internal/greet/greet.go")
	assert.True(t, slice.Pending, "the example slice should be scaffolded")
	assert.Contains(t, slice.Content, "package greet", "the slice is its own package")
	assert.Contains(t, slice.Content, "func Greet(", "the slice holds its use case")
	assert.Contains(t, slice.Content, "Greetings interface", "the slice declares the outbound port it consumes")
}

func TestPlanAppScaffoldsTheSliceTestWithStandardLibraryOnly(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	test := actionFor(t, actions, "payments/internal/greet/greet_test.go")
	assert.True(t, test.Pending, "the slice test should be scaffolded")
	assert.Contains(t, test.Content, "package greet_test", "the test lives in the slice's external test package")
	assert.Contains(t, test.Content, "github.com/org/repo/payments/internal/greet", "the test imports the slice under test")
	assert.NotContains(t, test.Content, "testify", "the scaffold test uses only the standard library")
}

func TestPlanAppScaffoldsAnInMemoryAdapter(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	adapter := actionFor(t, actions, "payments/internal/adapters/adapters.go")
	assert.True(t, adapter.Pending, "the adapters package should be scaffolded")
	assert.Contains(t, adapter.Content, "package adapters", "the adapter is its own package")
	assert.Contains(t, adapter.Content, "func (", "the adapter implements a Lookup method")
	assert.NotContains(t, adapter.Content, "/internal/greet", "the adapter satisfies the port structurally, without importing the slice")
}

func TestPlanAppEntryPointIsACompositionRoot(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	main := actionFor(t, actions, "payments/cmd/payments/main.go")
	assert.Contains(t, main.Content, "github.com/org/repo/payments/internal/adapters", "main builds the adapter")
	assert.Contains(t, main.Content, "github.com/org/repo/payments/internal/greet", "main calls the slice")
}

func TestPlanAppOmitsTheSharedUseCasesLayer(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	for _, a := range actions {
		assert.NotContains(t, a.Path, "internal/usecases", "a vertical slice owns its use case, so there is no shared use-cases layer")
		assert.NotEqual(t, "payments/internal/payments/doc.go", a.Path, "there is no app-named domain package; the domain lives in the slices")
	}
}

func TestPlanAppBoundaryTestEnforcesTheBoundary(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	boundary := actionFor(t, actions, "payments/internal/architecture/boundary_test.go").Content

	assert.Contains(t, boundary, "github.com/org/repo/payments", "boundary test should carry the app module path")
	assert.Contains(t, boundary, "/internal/adapters", "boundary test should forbid importing the adapters package")
	assert.NotContains(t, boundary, "testify", "boundary test should import only the standard library")
}

func TestPlanAppCreatesGoWorkWhenAbsent(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	work := actionFor(t, actions, "go.work")
	assert.True(t, work.Pending, "go.work should be created when absent")
	assert.Contains(t, work.Content, "use ./payments", "go.work should register the app")
	assert.Contains(t, work.Content, "go 1.26.4", "a new go.work should carry the Go version")
}

func TestPlanAppAppendsToExistingGoWork(t *testing.T) {
	fsys := fstest.MapFS{
		"go.work": &fstest.MapFile{Data: []byte("go 1.26.4\n\nuse ./billing\n")},
	}

	actions, err := bootstrap.PlanApp(fsys, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	work := actionFor(t, actions, "go.work")
	assert.True(t, work.Pending, "go.work should be updated to add the app")
	assert.Contains(t, work.Content, "use ./billing", "existing use directives should be preserved")
	assert.Contains(t, work.Content, "use ./payments", "the app should be appended")
}

func TestPlanAppSkipsGoWorkWhenAlreadyRegistered(t *testing.T) {
	fsys := fstest.MapFS{
		"go.work": &fstest.MapFile{Data: []byte("go 1.26.4\n\nuse ./payments\n")},
	}

	actions, err := bootstrap.PlanApp(fsys, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	assert.False(t, actionFor(t, actions, "go.work").Pending, "go.work should be skipped when the app is already registered")
}

func TestPlanAppSkipsExistingAppFile(t *testing.T) {
	fsys := fstest.MapFS{
		"payments/go.mod": &fstest.MapFile{Data: []byte("module keep.me\n")},
	}

	actions, err := bootstrap.PlanApp(fsys, "payments", "github.com/org/repo/payments", "1.26.4")
	require.NoError(t, err)

	assert.False(t, actionFor(t, actions, "payments/go.mod").Pending, "an existing app file should be skipped, not overwritten")
	assert.True(t, actionFor(t, actions, "payments/utilitas.yaml").Pending, "an absent app file should still be pending")
}

func TestPlanAppRejectsInvalidName(t *testing.T) {
	for _, name := range []string{"", "9lives", "svc/api", "-foo"} {
		_, err := bootstrap.PlanApp(fstest.MapFS{}, name, "example.com/"+name, "1.26.4")
		require.Errorf(t, err, "app name %q should be rejected", name)
	}
}

func TestPlanAppAllowsHyphenatedName(t *testing.T) {
	actions, err := bootstrap.PlanApp(fstest.MapFS{}, "my-service", "example.com/my-service", "1.26.4")
	require.NoError(t, err, "a hyphenated app name should be allowed")

	// The directory and entry point keep the hyphen; the slice keeps its own
	// fixed name, so no package identifier is derived from the app name.
	assert.True(t, actionFor(t, actions, "my-service/cmd/my-service/main.go").Pending, "the app directory should keep the hyphen")
	assert.True(t, actionFor(t, actions, "my-service/internal/greet/greet.go").Pending, "the slice lives under internal/greet regardless of the app name")
}

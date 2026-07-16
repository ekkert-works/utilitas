package release_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/release"
	"github.com/ekkert/utilitas/internal/version"
)

func versionWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

// TestApplyVersionsSkipsPyprojectSyncForDynamicProject checks that releasing a
// Python project whose version is dynamic writes its utilitas.yaml but leaves
// pyproject.toml untouched, since there is no static version to rewrite.
func TestApplyVersionsSkipsPyprojectSyncForDynamicProject(t *testing.T) {
	fsys := fstest.MapFS{
		"svc/pyproject.toml": &fstest.MapFile{Data: []byte("[project]\nname = \"svc\"\ndynamic = [\"version\"]\n")},
		"svc/utilitas.yaml":  &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
	entries := []version.PlanEntry{{
		Project: project.Project{Name: "svc", Language: project.Python, Root: "svc", DynamicVersion: true, Configured: true},
		Next:    "1.1.0",
	}}

	writes := map[string]string{}
	written, err := release.ApplyVersions(fsys, entries, func(path, content string) error {
		writes[path] = content
		return nil
	})

	require.NoError(t, err)
	assert.Contains(t, writes, "svc/utilitas.yaml", "the config version should still be written")
	assert.NotContains(t, writes, "svc/pyproject.toml", "a dynamic version has no manifest field to rewrite")
	assert.Equal(t, 1, written, "only the config counts as written")
}

// TestPlanVersionsComputesBumpsFromCommits checks that a feat commit under a
// project at 1.0.0 plans a minor bump to 1.1.0. An explicit base plans the one
// shared range in the default independent mode.
func TestPlanVersionsComputesBumpsFromCommits(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: add endpoint", Files: []string{"api/main.go"}}),
	}.source()

	entries, err := release.PlanVersions(versionWorkspace(), "main", false, source)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "1.1.0", entries[0].Next)
}

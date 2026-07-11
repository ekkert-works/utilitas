package usecases_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

func versionWorkspace() fstest.MapFS {
	return fstest.MapFS{
		"api/go.mod":        &fstest.MapFile{Data: []byte("module example.com/api\n")},
		"api/utilitas.yaml": &fstest.MapFile{Data: []byte("version: 1.0.0\n")},
	}
}

// TestPlanVersionsComputesBumpsFromCommits checks that a feat commit under a
// project at 1.0.0 plans a minor bump to 1.1.0. An explicit base plans the one
// shared range in the default independent mode.
func TestPlanVersionsComputesBumpsFromCommits(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: add endpoint", Files: []string{"api/main.go"}}),
	}.source()

	entries, err := usecases.PlanVersions(versionWorkspace(), "main", false, source)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "1.1.0", entries[0].Next)
}

package usecases_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// TestPlanTagsNamesEachReleasedProject checks that a released project yields a
// name@version tag.
func TestPlanTagsNamesEachReleasedProject(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: add endpoint", Files: []string{"api/main.go"}}),
	}.source()

	tags, err := usecases.PlanTags(versionWorkspace(), "main", false, source)
	require.NoError(t, err)
	require.Len(t, tags, 1)
	assert.Equal(t, "example.com/api@1.1.0", tags[0].Name)
}

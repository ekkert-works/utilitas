package usecases_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// TestChangelogRendersEntriesPerProject checks that a feat commit yields a
// changelog section for the released project naming the new version and change.
func TestChangelogRendersEntriesPerProject(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: add endpoint", Files: []string{"api/main.go"}}),
	}.source()

	changelogs, err := usecases.PlanChangelogs(versionWorkspace(), "main", false, source)
	require.NoError(t, err)
	require.Len(t, changelogs, 1)
	assert.Contains(t, changelogs[0].Section, "1.1.0", "section should name the new version")
	assert.Contains(t, changelogs[0].Section, "add endpoint", "section should name the change")
}

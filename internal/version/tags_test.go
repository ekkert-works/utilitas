package version_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestTagsNameProjectAtNextVersion(t *testing.T) {
	entries := []version.PlanEntry{
		{Project: project.Project{Name: "api"}, Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}

	tags := version.Tags(entries)

	require.Len(t, tags, 1)
	assert.Equal(t, "api@1.1.0", tags[0].Name)
}

func TestTagsSetReleaseMessage(t *testing.T) {
	entries := []version.PlanEntry{
		{Project: project.Project{Name: "api"}, Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}

	tags := version.Tags(entries)

	require.Len(t, tags, 1)
	assert.Equal(t, "Release api 1.1.0", tags[0].Message)
}

func TestTagsOnePerEntryInOrder(t *testing.T) {
	entries := []version.PlanEntry{
		{Project: project.Project{Name: "api"}, Next: "1.1.0"},
		{Project: project.Project{Name: "web"}, Next: "2.0.0"},
	}

	tags := version.Tags(entries)

	require.Len(t, tags, 2)
	assert.Equal(t, "api@1.1.0", tags[0].Name)
	assert.Equal(t, "web@2.0.0", tags[1].Name)
}

func TestTagsEmptyPlanHasNoTags(t *testing.T) {
	tags := version.Tags(nil)

	assert.Empty(t, tags)
}

package cli_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/version"
)

func TestTagCreatesTagPerReleasedProject(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}

	var created []string
	createTag := func(name, _ string) error {
		created = append(created, name)
		return nil
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false))

	want := []string{"example.com/api@1.1.0"}
	assert.Equal(t, want, created, "created tags")
}

func TestTagDefaultsToConfiguredProjectsOnly(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}

	var created []string
	createTag := func(name, _ string) error {
		created = append(created, name)
		return nil
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunTag(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), createTag, &out, false))

	assert.Empty(t, created, "unconfigured project should not be tagged by default")
}

func TestTagAllIncludesUnconfiguredProjects(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}

	var created []string
	createTag := func(name, _ string) error {
		created = append(created, name)
		return nil
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunTag(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), createTag, &out, true))

	taggedWeb := slices.ContainsFunc(created, func(name string) bool { return strings.Contains(name, "@org/web") })
	assert.Truef(t, taggedWeb, "--all should tag the released unconfigured project, got %v", created)
}

func TestTagReportsCreatedTagsToStdout(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	createTag := func(_, _ string) error { return nil }

	var out bytes.Buffer
	require.NoError(t, cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false))

	assert.Contains(t, out.String(), "created example.com/api@1.1.0", "stdout should list the created tag")
}

func TestTagCreatesNoTagsWhenNothingReleased(t *testing.T) {
	commits := []version.Commit{{Subject: "docs: tweak readme", Files: []string{"api/README.md"}}}

	called := false
	createTag := func(_, _ string) error {
		called = true
		return nil
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false))

	assert.False(t, called, "createTag should not be called for a non-releasing change")
	assert.Empty(t, out.String(), "stdout should be empty")
}

func TestTagReturnsErrorWhenCreateFails(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	wantErr := errors.New("tag already exists")
	createTag := func(_, _ string) error { return wantErr }

	var out bytes.Buffer
	err := cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false)
	require.ErrorIs(t, err, wantErr)
}

func TestTagLogsSummary(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	createTag := func(_, _ string) error { return nil }

	var logs, out bytes.Buffer
	require.NoError(t, cli.RunTag(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false))

	assert.Contains(t, logs.String(), "created tags", "missing the tag summary log")
	assert.Contains(t, logs.String(), "tags=", "summary should carry the tags field")
}

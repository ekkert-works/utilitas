package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
	"github.com/ekkert/utilitas/internal/version"
)

func TestChangelogCommandWritesPerProjectFiles(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")
	writeWorkspaceFile(t, dir, "api/utilitas.yaml", "version: 1.0.0\n")
	writeWorkspaceFile(t, dir, "web/go.mod", "module example.com/web\n")
	writeWorkspaceFile(t, dir, "web/utilitas.yaml", "version: 2.0.0\n")
	// api already has a changelog; the new section must land above it.
	writeWorkspaceFile(t, dir, "api/CHANGELOG.md", "# Changelog\n\n## 1.0.0\n\n### Features\n- first release\n")

	commits := []version.Commit{
		{Subject: "feat: add health endpoint", Files: []string{"api/main.go"}},
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, false))

	got, ok := readWorkspaceFile(t, dir, "api/CHANGELOG.md")
	require.True(t, ok, "api/CHANGELOG.md should exist")
	assert.Contains(t, got, "## 1.1.0", "api changelog should list the new release")
	assert.Contains(t, got, "- add health endpoint", "api changelog should list the new change")
	assert.Contains(t, got, "## 1.0.0", "api changelog should keep the existing release")
	assert.Less(t, strings.Index(got, "## 1.1.0"), strings.Index(got, "## 1.0.0"), "new release should sit above the old one")
	assert.Equal(t, 1, strings.Count(got, "# Changelog"), "changelog should keep a single title")

	_, webOK := readWorkspaceFile(t, dir, "web/CHANGELOG.md")
	assert.False(t, webOK, "web is unreleased and must not get a changelog")
}

func TestChangelogDefaultsToConfiguredProjectsOnly(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")
	writeWorkspaceFile(t, dir, "api/utilitas.yaml", "version: 1.0.0\n")
	writeWorkspaceFile(t, dir, "web/go.mod", "module example.com/web\n")

	commits := []version.Commit{
		{Subject: "feat: web feature", Files: []string{"web/main.go"}},
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, false))

	_, ok := readWorkspaceFile(t, dir, "web/CHANGELOG.md")
	assert.False(t, ok, "unconfigured project web should not get a changelog by default")
}

func TestChangelogAllIncludesUnconfiguredProjects(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")
	writeWorkspaceFile(t, dir, "api/utilitas.yaml", "version: 1.0.0\n")
	writeWorkspaceFile(t, dir, "web/go.mod", "module example.com/web\n")

	commits := []version.Commit{
		{Subject: "feat: web feature", Files: []string{"web/main.go"}},
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, true))

	_, ok := readWorkspaceFile(t, dir, "web/CHANGELOG.md")
	assert.True(t, ok, "--all should write a changelog for the released unconfigured project web")
}

func TestChangelogCommandWritesNothingWithoutReleases(t *testing.T) {
	dir := t.TempDir()
	writeWorkspaceFile(t, dir, "api/go.mod", "module example.com/api\n")
	writeWorkspaceFile(t, dir, "api/utilitas.yaml", "version: 1.0.0\n")

	// A docs commit bumps nothing, so nothing is released.
	commits := []version.Commit{
		{Subject: "docs: tidy the readme", Files: []string{"api/README.md"}},
	}

	var out bytes.Buffer
	require.NoError(t, cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, false))

	_, ok := readWorkspaceFile(t, dir, "api/CHANGELOG.md")
	assert.False(t, ok, "no release means no changelog file")
	assert.Empty(t, out.String(), "expected no output")
}

package cli_test

import (
	"bytes"
	"strings"
	"testing"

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
	if err := cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, false); err != nil {
		t.Fatalf("RunChangelog: %v", err)
	}

	got, ok := readWorkspaceFile(t, dir, "api/CHANGELOG.md")
	if !ok {
		t.Fatal("api/CHANGELOG.md should exist")
	}
	if !strings.Contains(got, "## 1.1.0") || !strings.Contains(got, "- add health endpoint") {
		t.Errorf("api changelog missing the new release:\n%s", got)
	}
	if !strings.Contains(got, "## 1.0.0") {
		t.Errorf("api changelog dropped the existing release:\n%s", got)
	}
	if strings.Index(got, "## 1.1.0") > strings.Index(got, "## 1.0.0") {
		t.Errorf("new release should sit above the old one:\n%s", got)
	}
	if strings.Count(got, "# Changelog") != 1 {
		t.Errorf("changelog should keep a single title:\n%s", got)
	}
	if _, ok := readWorkspaceFile(t, dir, "web/CHANGELOG.md"); ok {
		t.Error("web is unreleased and must not get a changelog")
	}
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
	if err := cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, false); err != nil {
		t.Fatalf("RunChangelog: %v", err)
	}

	if _, ok := readWorkspaceFile(t, dir, "web/CHANGELOG.md"); ok {
		t.Error("unconfigured project web should not get a changelog by default")
	}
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
	if err := cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, true); err != nil {
		t.Fatalf("RunChangelog: %v", err)
	}

	if _, ok := readWorkspaceFile(t, dir, "web/CHANGELOG.md"); !ok {
		t.Error("--all should write a changelog for the released unconfigured project web")
	}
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
	if err := cli.RunChangelog(nil, dir, "main", commitsReturning(commits...), &out, false); err != nil {
		t.Fatalf("RunChangelog: %v", err)
	}

	if _, ok := readWorkspaceFile(t, dir, "api/CHANGELOG.md"); ok {
		t.Error("no release means no changelog file")
	}
	if out.Len() != 0 {
		t.Errorf("expected no output, got %q", out.String())
	}
}

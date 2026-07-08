package cli_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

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
	if err := cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	want := []string{"example.com/api@1.1.0"}
	if !slices.Equal(created, want) {
		t.Errorf("created tags = %v, want %v", created, want)
	}
}

func TestTagDefaultsToConfiguredProjectsOnly(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}

	var created []string
	createTag := func(name, _ string) error {
		created = append(created, name)
		return nil
	}

	var out bytes.Buffer
	if err := cli.RunTag(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), createTag, &out, false); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	if len(created) != 0 {
		t.Errorf("unconfigured project should not be tagged by default, got %v", created)
	}
}

func TestTagAllIncludesUnconfiguredProjects(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: web feature", Files: []string{"web/index.js"}}}

	var created []string
	createTag := func(name, _ string) error {
		created = append(created, name)
		return nil
	}

	var out bytes.Buffer
	if err := cli.RunTag(nil, versionMixedWorkspace(), "main", commitsReturning(commits...), createTag, &out, true); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	if !slices.ContainsFunc(created, func(name string) bool { return strings.Contains(name, "@org/web") }) {
		t.Errorf("--all should tag the released unconfigured project, got %v", created)
	}
}

func TestTagReportsCreatedTagsToStdout(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	createTag := func(_, _ string) error { return nil }

	var out bytes.Buffer
	if err := cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	if !strings.Contains(out.String(), "created example.com/api@1.1.0") {
		t.Errorf("stdout missing the created tag:\n%s", out.String())
	}
}

func TestTagCreatesNoTagsWhenNothingReleased(t *testing.T) {
	commits := []version.Commit{{Subject: "docs: tweak readme", Files: []string{"api/README.md"}}}

	called := false
	createTag := func(_, _ string) error {
		called = true
		return nil
	}

	var out bytes.Buffer
	if err := cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	if called {
		t.Error("createTag was called, want no tags for a non-releasing change")
	}
	if out.Len() != 0 {
		t.Errorf("stdout = %q, want empty", out.String())
	}
}

func TestTagReturnsErrorWhenCreateFails(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	wantErr := errors.New("tag already exists")
	createTag := func(_, _ string) error { return wantErr }

	var out bytes.Buffer
	err := cli.RunTag(nil, versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false)
	if !errors.Is(err, wantErr) {
		t.Fatalf("RunTag error = %v, want %v", err, wantErr)
	}
}

func TestTagLogsSummary(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	createTag := func(_, _ string) error { return nil }

	var logs, out bytes.Buffer
	if err := cli.RunTag(infoLogger(&logs), versionWorkspace(), "main", commitsReturning(commits...), createTag, &out, false); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	if !strings.Contains(logs.String(), "created tags") || !strings.Contains(logs.String(), "tags=") {
		t.Errorf("missing the tag summary log\n%s", logs.String())
	}
}

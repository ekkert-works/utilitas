package cli_test

import (
	"bytes"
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
	if err := cli.RunTag(nil, versionWorkspace(), commits, createTag, &out); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	want := []string{"example.com/api@1.1.0"}
	if !slices.Equal(created, want) {
		t.Errorf("created tags = %v, want %v", created, want)
	}
}

func TestTagReportsCreatedTagsToStdout(t *testing.T) {
	commits := []version.Commit{{Subject: "feat: new thing", Files: []string{"api/main.go"}}}
	createTag := func(_, _ string) error { return nil }

	var out bytes.Buffer
	if err := cli.RunTag(nil, versionWorkspace(), commits, createTag, &out); err != nil {
		t.Fatalf("RunTag: %v", err)
	}

	if !strings.Contains(out.String(), "created example.com/api@1.1.0") {
		t.Errorf("stdout missing the created tag:\n%s", out.String())
	}
}

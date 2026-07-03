package version_test

import (
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/version"
)

func TestSetVersionUpdatesExistingVersion(t *testing.T) {
	existing := "name: example.com/api\nversion: 1.0.0\n"

	got, err := version.SetVersion(existing, "1.1.0")
	if err != nil {
		t.Fatalf("SetVersion: %v", err)
	}

	if !strings.Contains(got, "version: 1.1.0") {
		t.Errorf("version not updated to 1.1.0:\n%s", got)
	}
	if strings.Contains(got, "1.0.0") {
		t.Errorf("old version 1.0.0 still present:\n%s", got)
	}
}

func TestSetVersionPreservesCommentsAndOtherKeys(t *testing.T) {
	existing := "name: example.com/api # the module path\n" +
		"version: 1.0.0\n" +
		"tasks:\n" +
		"  build: go build ./...\n" +
		"  test: go test ./...\n"

	got, err := version.SetVersion(existing, "2.0.0")
	if err != nil {
		t.Fatalf("SetVersion: %v", err)
	}

	for _, want := range []string{
		"version: 2.0.0",
		"# the module path",
		"name: example.com/api",
		"build: go build ./...",
		"test: go test ./...",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output dropped %q:\n%s", want, got)
		}
	}

	if !(strings.Index(got, "name:") < strings.Index(got, "version:") &&
		strings.Index(got, "version:") < strings.Index(got, "tasks:")) {
		t.Errorf("key order not preserved:\n%s", got)
	}
}

func TestSetVersionInsertsVersionWhenAbsent(t *testing.T) {
	existing := "name: example.com/api\ntasks:\n  build: go build ./...\n"

	got, err := version.SetVersion(existing, "1.0.0")
	if err != nil {
		t.Fatalf("SetVersion: %v", err)
	}

	if !strings.Contains(got, "version: 1.0.0") {
		t.Errorf("version field not inserted:\n%s", got)
	}
	if !strings.Contains(got, "name: example.com/api") || !strings.Contains(got, "build: go build ./...") {
		t.Errorf("existing keys dropped when inserting version:\n%s", got)
	}
}

func TestSetVersionErrorsOnMalformedYAML(t *testing.T) {
	_, err := version.SetVersion("version: [1, 2", "1.0.0")
	if err == nil {
		t.Fatal("expected an error for malformed YAML, got nil")
	}
}

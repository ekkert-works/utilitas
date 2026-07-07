package version_test

import (
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/version"
)

func TestSetPyprojectVersionUpdatesProjectVersion(t *testing.T) {
	existing := `[build-system]
requires = ["hatchling"]

[project]
name = "svc"
# the version we ship
version = "1.0.0"
dependencies = ["requests>=2"]
`
	want := strings.Replace(existing, "1.0.0", "1.1.0", 1)

	got, err := version.SetPyprojectVersion(existing, "1.1.0")
	if err != nil {
		t.Fatalf("SetPyprojectVersion: %v", err)
	}
	if got != want {
		t.Errorf("did not preserve everything but the version value\ngot:\n%s\nwant:\n%s", got, want)
	}
}

package version_test

import (
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/version"
)

func TestSetPackageJSONVersionUpdatesTopLevelVersion(t *testing.T) {
	existing := `{
  "name": "@org/web",
  "version": "1.0.0",
  "dependencies": {
    "react": "^18"
  }
}
`
	want := strings.Replace(existing, "1.0.0", "1.1.0", 1)

	got, err := version.SetPackageJSONVersion(existing, "1.1.0")
	if err != nil {
		t.Fatalf("SetPackageJSONVersion: %v", err)
	}
	if got != want {
		t.Errorf("did not preserve everything but the version value\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestSetPackageJSONVersionLeavesNestedVersionUntouched(t *testing.T) {
	existing := `{
  "name": "@org/web",
  "scripts": {
    "version": "echo bump"
  },
  "version": "1.0.0"
}
`
	got, err := version.SetPackageJSONVersion(existing, "1.1.0")
	if err != nil {
		t.Fatalf("SetPackageJSONVersion: %v", err)
	}

	if !strings.Contains(got, `"version": "echo bump"`) {
		t.Errorf("nested scripts.version was changed:\n%s", got)
	}
	if !strings.Contains(got, `"version": "1.1.0"`) {
		t.Errorf("top-level version not updated to 1.1.0:\n%s", got)
	}
	if strings.Contains(got, "1.0.0") {
		t.Errorf("old top-level version still present:\n%s", got)
	}
}

func TestSetPackageJSONVersionErrorsWhenNoTopLevelVersion(t *testing.T) {
	existing := `{
  "name": "@org/web"
}
`
	_, err := version.SetPackageJSONVersion(existing, "1.1.0")
	if err == nil {
		t.Fatal("expected an error when package.json has no top-level version, got nil")
	}
}

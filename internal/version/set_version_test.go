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

package usecases_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// TestPlanTagsNamesEachReleasedProject checks that a released project yields a
// name@version tag.
func TestPlanTagsNamesEachReleasedProject(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: add endpoint", Files: []string{"api/main.go"}}),
	}.source()

	tags, err := usecases.PlanTags(versionWorkspace(), "main", false, source)
	if err != nil {
		t.Fatalf("PlanTags: %v", err)
	}
	if len(tags) != 1 {
		t.Fatalf("tags = %d, want 1", len(tags))
	}
	if tags[0].Name != "example.com/api@1.1.0" {
		t.Errorf("tag name = %q, want example.com/api@1.1.0", tags[0].Name)
	}
}

package usecases_test

import (
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/ekkert/utilitas/internal/version"
)

// TestChangelogRendersEntriesPerProject checks that a feat commit yields a
// changelog section for the released project naming the new version and change.
func TestChangelogRendersEntriesPerProject(t *testing.T) {
	source := commitSourceStub{
		commits: fixedCommits(version.Commit{Subject: "feat: add endpoint", Files: []string{"api/main.go"}}),
	}.source()

	changelogs, err := usecases.PlanChangelogs(versionWorkspace(), "main", false, source)
	if err != nil {
		t.Fatalf("PlanChangelogs: %v", err)
	}
	if len(changelogs) != 1 {
		t.Fatalf("changelogs = %d, want 1", len(changelogs))
	}
	if !strings.Contains(changelogs[0].Section, "1.1.0") || !strings.Contains(changelogs[0].Section, "add endpoint") {
		t.Errorf("section missing the release:\n%s", changelogs[0].Section)
	}
}

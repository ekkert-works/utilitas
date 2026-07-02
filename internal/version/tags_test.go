package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

func TestTagsNameProjectAtNextVersion(t *testing.T) {
	entries := []version.PlanEntry{
		{Project: project.Project{Name: "api"}, Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}

	tags := version.Tags(entries)

	if len(tags) != 1 {
		t.Fatalf("Tags returned %d tags, want 1", len(tags))
	}
	if tags[0].Name != "api@1.1.0" {
		t.Errorf("tag name = %q, want api@1.1.0", tags[0].Name)
	}
}

func TestTagsSetReleaseMessage(t *testing.T) {
	entries := []version.PlanEntry{
		{Project: project.Project{Name: "api"}, Bump: version.Minor, Current: "1.0.0", Next: "1.1.0"},
	}

	tags := version.Tags(entries)

	if len(tags) != 1 {
		t.Fatalf("Tags returned %d tags, want 1", len(tags))
	}
	if tags[0].Message != "Release api 1.1.0" {
		t.Errorf("tag message = %q, want %q", tags[0].Message, "Release api 1.1.0")
	}
}

func TestTagsOnePerEntryInOrder(t *testing.T) {
	entries := []version.PlanEntry{
		{Project: project.Project{Name: "api"}, Next: "1.1.0"},
		{Project: project.Project{Name: "web"}, Next: "2.0.0"},
	}

	tags := version.Tags(entries)

	if len(tags) != 2 {
		t.Fatalf("Tags returned %d tags, want 2", len(tags))
	}
	if tags[0].Name != "api@1.1.0" || tags[1].Name != "web@2.0.0" {
		t.Errorf("tags = %+v, want api@1.1.0 then web@2.0.0", tags)
	}
}

func TestTagsEmptyPlanHasNoTags(t *testing.T) {
	tags := version.Tags(nil)

	if len(tags) != 0 {
		t.Errorf("Tags returned %d tags, want 0", len(tags))
	}
}

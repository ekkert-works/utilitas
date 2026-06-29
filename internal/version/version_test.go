package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/version"
)

func TestParseBumpFromConventionalCommit(t *testing.T) {
	cases := []struct {
		subject string
		want    version.Bump
	}{
		{"feat: add a thing", version.Minor},
		{"feat(api): add a scoped thing", version.Minor},
		{"fix: correct a bug", version.Patch},
		{"fix(db): scoped fix", version.Patch},
		{"feat(api)!: breaking change", version.Major},
		{"fix!: urgent breaking change", version.Major},
		{"chore: tidy up", version.None},
		{"docs(readme): update", version.None},
		{"not a conventional commit", version.None},
	}

	for _, tc := range cases {
		if got := version.ParseBump(tc.subject); got != tc.want {
			t.Errorf("ParseBump(%q) = %v, want %v", tc.subject, got, tc.want)
		}
	}
}

func TestHighestBumpWins(t *testing.T) {
	if got := version.HighestBump([]string{"fix: a", "feat: b", "chore: c"}); got != version.Minor {
		t.Errorf("HighestBump(patch,minor,none) = %v, want Minor", got)
	}
	if got := version.HighestBump([]string{"fix: a", "feat!: b"}); got != version.Major {
		t.Errorf("HighestBump(patch,major) = %v, want Major", got)
	}
	if got := version.HighestBump(nil); got != version.None {
		t.Errorf("HighestBump(none) = %v, want None", got)
	}
}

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

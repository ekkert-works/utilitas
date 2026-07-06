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
		if got := version.ParseBump(tc.subject, ""); got != tc.want {
			t.Errorf("ParseBump(%q) = %v, want %v", tc.subject, got, tc.want)
		}
	}
}

func TestParseBumpHonorsBreakingChangeFooter(t *testing.T) {
	body := "Add pagination to list endpoints.\n\nBREAKING CHANGE: list endpoints now require a cursor."
	if got := version.ParseBump("feat: paginate lists", body); got != version.Major {
		t.Errorf("ParseBump with a BREAKING CHANGE footer = %v, want Major", got)
	}
}

func TestParseBumpHonorsHyphenatedBreakingChangeFooter(t *testing.T) {
	body := "BREAKING-CHANGE: config keys were renamed."
	if got := version.ParseBump("fix: rename config keys", body); got != version.Major {
		t.Errorf("ParseBump with a BREAKING-CHANGE footer = %v, want Major", got)
	}
}

func TestParseBumpIgnoresNonFooterBreakingMention(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"lowercase mention", "This is not a breaking change: promise."},
		{"uppercase not at line start", "See the note here: BREAKING CHANGE: nope."},
	}

	for _, tc := range cases {
		if got := version.ParseBump("feat: a change", tc.body); got != version.Minor {
			t.Errorf("%s: ParseBump = %v, want Minor (no footer)", tc.name, got)
		}
	}
}

func TestIncrementBySemverBump(t *testing.T) {
	cases := []struct {
		current string
		bump    version.Bump
		want    string
	}{
		{"1.2.3", version.Major, "2.0.0"},
		{"1.2.3", version.Minor, "1.3.0"},
		{"1.2.3", version.Patch, "1.2.4"},
		{"1.2.3", version.None, "1.2.3"},
		{"v0.1.0", version.Minor, "v0.2.0"},
	}

	for _, tc := range cases {
		got, err := version.Increment(tc.current, tc.bump)
		if err != nil {
			t.Errorf("Increment(%q, %v) errored: %v", tc.current, tc.bump, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Increment(%q, %v) = %q, want %q", tc.current, tc.bump, got, tc.want)
		}
	}
}

func TestIncrementRejectsInvalidVersion(t *testing.T) {
	if _, err := version.Increment("not-a-version", version.Patch); err == nil {
		t.Error("expected an error for an invalid version")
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

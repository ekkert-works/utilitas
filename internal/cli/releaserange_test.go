package cli

import "testing"

func constTag(value string, ok bool) func() (string, bool) {
	return func() (string, bool) { return value, ok }
}

func TestReleaseRangeUsesExplicitBaseOverTag(t *testing.T) {
	if got := releaseRange("develop", constTag("api@1.0.0", true)); got != "develop" {
		t.Errorf("releaseRange with --base = %q, want develop", got)
	}
}

func TestReleaseRangeFallsBackToLastTag(t *testing.T) {
	if got := releaseRange("", constTag("api@1.0.0", true)); got != "api@1.0.0" {
		t.Errorf("releaseRange without --base = %q, want the last tag api@1.0.0", got)
	}
}

func TestReleaseRangeIsEmptyWhenNoTag(t *testing.T) {
	if got := releaseRange("", constTag("", false)); got != "" {
		t.Errorf("releaseRange with no tag = %q, want empty for full history", got)
	}
}

func TestReleaseRangeDoesNotLookUpTagWhenBaseIsExplicit(t *testing.T) {
	calls := 0
	lastTag := func() (string, bool) {
		calls++
		return "api@1.0.0", true
	}
	releaseRange("develop", lastTag)
	if calls != 0 {
		t.Errorf("lastTag called %d times, want 0 when --base is explicit", calls)
	}
}

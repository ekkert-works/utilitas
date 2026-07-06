package cli

import "testing"

func constDetect(value string) func() string {
	return func() string { return value }
}

func TestBaseRefUsesExplicitBaseOverDetected(t *testing.T) {
	if got := baseRef("develop", constDetect("master")); got != "develop" {
		t.Errorf("baseRef with explicit --base = %q, want develop", got)
	}
}

func TestBaseRefFallsBackToDetectedBranch(t *testing.T) {
	if got := baseRef("", constDetect("master")); got != "master" {
		t.Errorf("baseRef without --base = %q, want the detected master", got)
	}
}

func TestBaseRefDefaultsToMainWhenNothingDetected(t *testing.T) {
	if got := baseRef("", constDetect("")); got != "main" {
		t.Errorf("baseRef with nothing detected = %q, want main", got)
	}
}

func TestBaseRefDoesNotDetectWhenBaseIsExplicit(t *testing.T) {
	calls := 0
	detect := func() string {
		calls++
		return "master"
	}
	baseRef("develop", detect)
	if calls != 0 {
		t.Errorf("detect called %d times, want 0 when --base is explicit", calls)
	}
}

func TestBaseRefDetectsOnlyWhenNoBaseGiven(t *testing.T) {
	calls := 0
	detect := func() string {
		calls++
		return "master"
	}
	if got := baseRef("", detect); got != "master" {
		t.Errorf("baseRef = %q, want master", got)
	}
	if calls != 1 {
		t.Errorf("detect called %d times, want exactly 1", calls)
	}
}

package cli

import "testing"

func TestBaseRefPrefersSince(t *testing.T) {
	if got := baseRef("HEAD~3", "develop", "master"); got != "HEAD~3" {
		t.Errorf("baseRef with --since = %q, want HEAD~3", got)
	}
}

func TestBaseRefUsesExplicitBaseOverDetected(t *testing.T) {
	if got := baseRef("", "develop", "master"); got != "develop" {
		t.Errorf("baseRef with explicit --base = %q, want develop", got)
	}
}

func TestBaseRefFallsBackToDetectedBranch(t *testing.T) {
	if got := baseRef("", "", "master"); got != "master" {
		t.Errorf("baseRef without --base = %q, want the detected master", got)
	}
}

func TestBaseRefDefaultsToMainWhenNothingDetected(t *testing.T) {
	if got := baseRef("", "", ""); got != "main" {
		t.Errorf("baseRef with nothing detected = %q, want main", got)
	}
}

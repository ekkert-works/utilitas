package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func constDetect(value string) func() string {
	return func() string { return value }
}

func TestBaseRefUsesExplicitBaseOverDetected(t *testing.T) {
	assert.Equal(t, "develop", baseRef("develop", constDetect("master")), "explicit --base should win")
}

func TestBaseRefFallsBackToDetectedBranch(t *testing.T) {
	assert.Equal(t, "master", baseRef("", constDetect("master")), "without --base should use the detected branch")
}

func TestBaseRefDefaultsToMainWhenNothingDetected(t *testing.T) {
	assert.Equal(t, "main", baseRef("", constDetect("")), "with nothing detected should default to main")
}

func TestBaseRefDoesNotDetectWhenBaseIsExplicit(t *testing.T) {
	calls := 0
	detect := func() string {
		calls++
		return "master"
	}
	baseRef("develop", detect)
	assert.Zero(t, calls, "detect should not be called when --base is explicit")
}

func TestBaseRefDetectsOnlyWhenNoBaseGiven(t *testing.T) {
	calls := 0
	detect := func() string {
		calls++
		return "master"
	}
	assert.Equal(t, "master", baseRef("", detect))
	assert.Equal(t, 1, calls, "detect should be called exactly once")
}

package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/version"
)

func TestHighestOrdersNumerically(t *testing.T) {
	cases := map[string]struct {
		versions []string
		want     string
	}{
		"minor orders numerically not lexically": {[]string{"1.9.0", "1.10.0"}, "1.10.0"},
		"patch orders numerically":                {[]string{"2.0.9", "2.0.10"}, "2.0.10"},
		"major wins":                              {[]string{"1.99.0", "2.0.0"}, "2.0.0"},
		"tolerates a leading v":                   {[]string{"1.5.0", "v2.0.0"}, "v2.0.0"},
		"single version":                          {[]string{"0.3.1"}, "0.3.1"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := version.Highest(c.versions)
			if err != nil {
				t.Fatalf("Highest(%v): %v", c.versions, err)
			}
			if got != c.want {
				t.Errorf("Highest(%v) = %q, want %q", c.versions, got, c.want)
			}
		})
	}
}

func TestHighestRejectsInvalidVersion(t *testing.T) {
	if _, err := version.Highest([]string{"1.0.0", "not-semver"}); err == nil {
		t.Error("Highest with an invalid version = nil error, want an error")
	}
}

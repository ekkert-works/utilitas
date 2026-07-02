package version_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/version"
)

func TestMergeIntoChangelogCreatesTitledFile(t *testing.T) {
	section := "## 1.1.0\n\n### Features\n- add health endpoint\n"

	got := version.MergeIntoChangelog("", section)

	want := "# Changelog\n\n## 1.1.0\n\n### Features\n- add health endpoint\n"
	if got != want {
		t.Errorf("merged =\n%q\nwant\n%q", got, want)
	}
}

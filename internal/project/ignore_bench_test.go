package project

import (
	"strings"
	"testing"
)

var sinkVerdict verdict

// BenchmarkGitignoreVerdict measures a single verdict against a matcher with a
// realistic mix of literals, globs, any-depth, prefix, and negation patterns,
// on a deeply nested path. It isolates the per-segment glob cost.
func BenchmarkGitignoreVerdict(b *testing.B) {
	content := []byte(strings.Join([]string{
		"node_modules/",
		"dist/",
		"*.log",
		"**/tmp/",
		"build/**",
		"vendor/",
		"!vendor/keep/",
		"coverage",
		"*.tmp",
		"docs/*.pdf",
	}, "\n"))
	ignore := parseGitignore(content)
	relPath := "svc003/proj00042/src/components/widget/index.test.log"

	b.ReportAllocs()
	for b.Loop() {
		sinkVerdict = ignore.verdictFor(relPath, false)
	}
}

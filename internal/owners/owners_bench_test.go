package owners_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ekkert/utilitas/internal/owners"
)

// codeowners builds a CODEOWNERS with the given number of directory-prefix
// rules, matching the synthetic workspace layout.
func codeowners(patterns int) string {
	var b strings.Builder
	for i := range patterns {
		fmt.Fprintf(&b, "svc%03d/proj%05d/ @team%d\n", i/100, i, i%20)
	}
	return b.String()
}

var (
	sinkOwners []string
	sinkOK     bool
	sinkRules  []owners.Rule
)

// BenchmarkResolve measures the per-path linear scan over all rules, which
// cannot early-exit under last-match-wins.
func BenchmarkResolve(b *testing.B) {
	for _, patterns := range []int{50, 500, 2000} {
		rules := owners.Parse(codeowners(patterns))
		last := patterns - 1
		path := fmt.Sprintf("svc%03d/proj%05d/src/main.go", last/100, last)
		b.Run(fmt.Sprintf("patterns=%d", patterns), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sinkOwners, sinkOK = owners.Resolve(rules, path)
			}
		})
	}
}

func BenchmarkParse(b *testing.B) {
	for _, lines := range []int{100, 1000} {
		content := codeowners(lines)
		b.Run(fmt.Sprintf("lines=%d", lines), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sinkRules = owners.Parse(content)
			}
		})
	}
}

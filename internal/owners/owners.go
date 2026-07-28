// Package owners resolves project and path ownership from a CODEOWNERS file.
package owners

import (
	"path"
	"strings"

	"github.com/ekkert/utilitas/internal/glob"
)

// Rule maps a path pattern to its owners, as one CODEOWNERS line.
type Rule struct {
	Pattern string
	Owners  []string
}

// Parse reads CODEOWNERS content into ordered rules, skipping blank and comment
// lines. Order is preserved so later rules can override earlier ones.
func Parse(content string) []Rule {
	var rules []Rule
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		rules = append(rules, Rule{Pattern: fields[0], Owners: fields[1:]})
	}
	return rules
}

// Resolve returns the owners of the last rule whose pattern matches the path,
// following CODEOWNERS last-match-wins semantics. It reports false when no rule matches.
func Resolve(rules []Rule, filePath string) ([]string, bool) {
	filePath = path.Clean(filePath)

	var owners []string
	found := false
	for _, rule := range rules {
		if matches(rule.Pattern, filePath) {
			owners = rule.Owners
			found = true
		}
	}
	return owners, found
}

// matches reports whether a CODEOWNERS pattern matches the path.
func matches(pattern, filePath string) bool {
	return glob.Match(compilePattern(pattern), filePath)
}

// compilePattern rewrites a CODEOWNERS pattern as a root-anchored glob pattern
// matching the same paths. A pattern is anchored to the root when it starts with
// a slash or holds one anywhere but its end; otherwise it matches at any depth,
// as if written with a leading "**/". A trailing slash names a directory, which
// owns every path below it: the "/*/**" tail demands at least one segment there,
// so the pattern never matches a file carrying the directory's own name.
func compilePattern(pattern string) string {
	core, dirOnly := strings.CutSuffix(strings.TrimPrefix(pattern, "/"), "/")
	anchored := strings.HasPrefix(pattern, "/") || strings.Contains(core, "/")

	if !anchored {
		core = "**/" + core
	}
	if dirOnly {
		return core + "/*/**"
	}
	return core
}

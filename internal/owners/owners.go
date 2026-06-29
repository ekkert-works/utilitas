// Package owners resolves project and path ownership from a CODEOWNERS file.
package owners

import (
	"path"
	"strings"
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

// matches reports whether a CODEOWNERS pattern matches the path. It supports the
// common forms: "*" (everything), "*.ext" (by extension), a trailing-slash
// directory prefix, and an anchored path or path prefix.
func matches(pattern, filePath string) bool {
	switch {
	case pattern == "*":
		return true
	case strings.HasPrefix(pattern, "*."):
		return strings.HasSuffix(filePath, pattern[1:])
	case strings.HasSuffix(pattern, "/"):
		dir := strings.Trim(pattern, "/")
		return filePath == dir || strings.HasPrefix(filePath, dir+"/")
	default:
		anchored := strings.TrimPrefix(pattern, "/")
		return filePath == anchored || strings.HasPrefix(filePath, anchored+"/")
	}
}

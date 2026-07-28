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

// Parse reads CODEOWNERS content into ordered rules, skipping blank lines,
// comment lines, and any line whose pattern uses an unsupported form. Order is
// preserved so later rules can override earlier ones.
func Parse(content string) []Rule {
	var rules []Rule
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if unsupportedPattern(fields[0]) {
			continue
		}
		rules = append(rules, Rule{Pattern: fields[0], Owners: fields[1:]})
	}
	return rules
}

// splitPattern separates a pattern into its path and the two facts every reader
// of a pattern needs: whether it is anchored to the workspace root, and whether
// it names a directory. Matching and shadow detection both derive their answers
// from this, so the two agree on what a pattern means.
func splitPattern(pattern string) (core string, anchored, dirOnly bool) {
	core, dirOnly = strings.CutSuffix(strings.TrimPrefix(pattern, "/"), "/")
	anchored = strings.HasPrefix(pattern, "/") || strings.Contains(core, "/")
	return core, anchored, dirOnly
}

// unsupportedPattern reports whether the pattern uses a form the CODEOWNERS spec
// excludes from the gitignore syntax it borrows: negation, a character range,
// three consecutive asterisks, or an escaped leading "#". A line carrying one is
// invalid, and an invalid line is skipped.
func unsupportedPattern(pattern string) bool {
	return strings.HasPrefix(pattern, "!") ||
		strings.ContainsAny(pattern, "[]") ||
		strings.Contains(pattern, "***") ||
		strings.HasPrefix(pattern, `\#`)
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
	for _, compiled := range compilePattern(pattern) {
		if glob.Match(compiled, filePath) {
			return true
		}
	}
	return false
}

// compilePattern rewrites a CODEOWNERS pattern as a root-anchored glob pattern
// matching the same paths. A pattern is anchored to the root when it starts with
// a slash or holds one anywhere but its end; otherwise it matches at any depth,
// as if written with a leading "**/". A trailing slash names a directory, which
// owns every path below it: the "/*/**" tail demands at least one segment there,
// so the pattern never matches a file carrying the directory's own name.
//
// A last segment of "*" matches exactly one segment and never descends, which is
// why "docs/*" owns a file directly in docs but nothing deeper. Any other last
// segment may name a directory, so it owns both the path and its subtree, and
// needs a second pattern to say so.
func compilePattern(pattern string) []string {
	core, anchored, dirOnly := splitPattern(pattern)

	if !anchored {
		core = "**/" + core
	}
	subtree := core + "/*/**"

	switch last := path.Base(core); {
	case dirOnly:
		return []string{subtree}
	case last == "*" || last == "**":
		return []string{core}
	default:
		return []string{core, subtree}
	}
}

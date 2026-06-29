// Package owners resolves project and path ownership from a CODEOWNERS file.
package owners

import "strings"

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

package owners

import "strings"

// ProblemKind classifies a CODEOWNERS problem.
type ProblemKind string

const (
	// Malformed marks a non-comment line that declares a pattern but no owner.
	Malformed ProblemKind = "malformed"
)

// Problem is a single issue found in a CODEOWNERS file.
type Problem struct {
	Line    int
	Kind    ProblemKind
	Pattern string
}

// Validate reads CODEOWNERS content and reports every problem it finds. Line
// numbers are 1-based and count blank and comment lines.
func Validate(content string) []Problem {
	var problems []Problem
	for index, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			problems = append(problems, Problem{Line: index + 1, Kind: Malformed, Pattern: fields[0]})
		}
	}
	return problems
}

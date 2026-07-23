package owners

import (
	"regexp"
	"strings"
)

// ProblemKind classifies a CODEOWNERS problem.
type ProblemKind string

const (
	// Malformed marks a non-comment line that declares a pattern but no owner.
	Malformed ProblemKind = "malformed"
	// InvalidOwner marks an owner token that is not a handle, team, or email.
	InvalidOwner ProblemKind = "invalid-owner"
)

// Problem is a single issue found in a CODEOWNERS file.
type Problem struct {
	Line    int
	Kind    ProblemKind
	Pattern string
	Owner   string
}

// handleOrTeam matches a GitHub user handle (@name) or team (@org/team).
var handleOrTeam = regexp.MustCompile(`^@[A-Za-z0-9][A-Za-z0-9-]*(/[A-Za-z0-9._-]+)?$`)

// email matches a local@domain.tld owner token.
var email = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func validOwner(token string) bool {
	return handleOrTeam.MatchString(token) || email.MatchString(token)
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
			continue
		}

		pattern, tokens := fields[0], fields[1:]
		for _, token := range tokens {
			if !validOwner(token) {
				problems = append(problems, Problem{Line: index + 1, Kind: InvalidOwner, Pattern: pattern, Owner: token})
			}
		}
	}
	return problems
}

package version

import (
	"errors"
	"strings"
)

// SetPyprojectVersion returns pyproject.toml content with the version field in the
// [project] table set to next. It rewrites only the value between the quotes, so
// key order, indentation, comments, and any version key in another table are left
// untouched. It errors when the [project] table has no version field.
func SetPyprojectVersion(existing, next string) (string, error) {
	start, end, err := projectVersionSpan(existing)
	if err != nil {
		return "", err
	}
	return existing[:start] + next + existing[end:], nil
}

// projectVersionSpan returns the byte range of the version value between its
// quotes, scanning line by line while tracking the current table so a version key
// outside [project] is ignored.
func projectVersionSpan(content string) (int, int, error) {
	table := ""
	offset := 0
	for _, line := range strings.SplitAfter(content, "\n") {
		code := stripComment(line)
		trimmed := strings.TrimSpace(code)

		if strings.HasPrefix(trimmed, "[") {
			table = strings.TrimSpace(strings.Trim(trimmed, "[]"))
			offset += len(line)
			continue
		}

		if table == "project" && isVersionKey(code) {
			return quotedValueSpan(code, offset)
		}
		offset += len(line)
	}
	return 0, 0, errors.New("pyproject.toml has no [project] version field")
}

// stripComment drops a trailing TOML comment. A version value never contains a
// '#', so cutting at the first one is safe for the lines this scan inspects.
func stripComment(line string) string {
	return strings.SplitN(line, "#", 2)[0]
}

// isVersionKey reports whether a key line assigns the bare version key.
func isVersionKey(code string) bool {
	key, _, found := strings.Cut(code, "=")
	return found && strings.TrimSpace(key) == "version"
}

// quotedValueSpan returns the absolute byte range of the string between the first
// pair of matching quotes in code, offset from the start of the line.
func quotedValueSpan(code string, offset int) (int, int, error) {
	open := strings.IndexAny(code, `"'`)
	if open < 0 {
		return 0, 0, errors.New("pyproject.toml version is not a string")
	}
	rest := code[open+1:]
	closeRel := strings.IndexByte(rest, code[open])
	if closeRel < 0 {
		return 0, 0, errors.New("pyproject.toml version is not a string")
	}
	start := offset + open + 1
	return start, start + closeRel, nil
}

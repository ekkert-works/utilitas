package affected

import (
	"path"
	"strings"
)

// matchesGlob reports whether filePath matches the glob pattern. Patterns are
// anchored to the workspace root and split on "/"; within a segment path.Match
// handles *, ?, and character classes, none of which cross a separator.
func matchesGlob(pattern, filePath string) bool {
	return matchSegments(strings.Split(pattern, "/"), strings.Split(filePath, "/"))
}

// matchSegments reports whether the pattern segments align with the path
// segments one for one.
func matchSegments(patternSegments, pathSegments []string) bool {
	if len(patternSegments) != len(pathSegments) {
		return false
	}
	for i, segment := range patternSegments {
		if ok, err := path.Match(segment, pathSegments[i]); err != nil || !ok {
			return false
		}
	}
	return true
}

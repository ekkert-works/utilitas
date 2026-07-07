// Package glob matches slash-separated paths against anchored glob patterns.
package glob

import (
	"path"
	"strings"
)

// Match reports whether filePath matches the glob pattern. Patterns are anchored
// to the workspace root and split on "/"; within a segment path.Match handles *,
// ?, and character classes, none of which cross a separator, and a "**" segment
// matches zero or more path segments.
func Match(pattern, filePath string) bool {
	return matchSegments(strings.Split(pattern, "/"), strings.Split(filePath, "/"))
}

// matchSegments reports whether the pattern segments align with the path
// segments. A "**" segment spans zero or more path segments, so the rest of the
// pattern is tried against every remaining suffix of the path.
func matchSegments(patternSegments, pathSegments []string) bool {
	for len(patternSegments) > 0 {
		head := patternSegments[0]
		if head == "**" {
			return matchAfterDoubleStar(patternSegments[1:], pathSegments)
		}
		if len(pathSegments) == 0 {
			return false
		}
		if ok, err := path.Match(head, pathSegments[0]); err != nil || !ok {
			return false
		}
		patternSegments = patternSegments[1:]
		pathSegments = pathSegments[1:]
	}
	return len(pathSegments) == 0
}

// matchAfterDoubleStar reports whether the pattern remaining after a "**"
// matches some suffix of the path. A trailing "**" (nothing remaining) matches
// any suffix, including none.
func matchAfterDoubleStar(remaining, pathSegments []string) bool {
	if len(remaining) == 0 {
		return true
	}
	for start := 0; start <= len(pathSegments); start++ {
		if matchSegments(remaining, pathSegments[start:]) {
			return true
		}
	}
	return false
}

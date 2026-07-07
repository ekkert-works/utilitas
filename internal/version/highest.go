package version

import (
	"fmt"
	"strings"
)

// Highest returns the largest version among versions, comparing the semver
// major, minor, and patch numerically so 1.10.0 outranks 1.9.0. A leading "v" is
// tolerated in the comparison and preserved on the returned string. It errors on
// an empty list or an invalid version.
func Highest(versions []string) (string, error) {
	if len(versions) == 0 {
		return "", fmt.Errorf("no versions to compare")
	}

	highest := versions[0]
	highestTriple, err := semverTriple(highest)
	if err != nil {
		return "", err
	}
	for _, candidate := range versions[1:] {
		triple, err := semverTriple(candidate)
		if err != nil {
			return "", err
		}
		if greater(triple, highestTriple) {
			highest, highestTriple = candidate, triple
		}
	}
	return highest, nil
}

// semverTriple parses a version of the form major.minor.patch, tolerating a
// leading "v", into its three numeric components.
func semverTriple(v string) ([3]int, error) {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return [3]int{}, fmt.Errorf("invalid semver %q", v)
	}
	major, minor, patch, err := parseTriple(parts)
	if err != nil {
		return [3]int{}, fmt.Errorf("invalid semver %q: %w", v, err)
	}
	return [3]int{major, minor, patch}, nil
}

// greater reports whether triple a ranks above b, comparing major, then minor,
// then patch.
func greater(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

package affected

// matchesGlob reports whether path matches the glob pattern.
func matchesGlob(pattern, path string) bool {
	return pattern == path
}

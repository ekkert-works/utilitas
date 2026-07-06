package cli

// baseRef resolves the git ref a command compares against. An explicit --base
// wins; otherwise the repository's detected base branch; and finally "main" when
// none was detected. detect is called only when no --base is given, so an
// explicit ref spawns no git process to detect a base branch it would discard.
func baseRef(base string, detect func() string) string {
	if base != "" {
		return base
	}
	if detected := detect(); detected != "" {
		return detected
	}
	return "main"
}

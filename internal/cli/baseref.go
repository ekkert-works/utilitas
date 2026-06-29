package cli

// baseRef resolves the git ref a command compares against. An explicit --since
// wins; otherwise an explicit --base; otherwise the repository's detected base
// branch; and finally "main" when none was detected.
func baseRef(since, base, detected string) string {
	switch {
	case since != "":
		return since
	case base != "":
		return base
	case detected != "":
		return detected
	default:
		return "main"
	}
}

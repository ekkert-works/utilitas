package cli

// baseRef resolves the git ref a command compares against. An explicit --since
// wins; otherwise an explicit --base; otherwise the repository's detected base
// branch; and finally "main" when none was detected. detect is called only when
// neither --since nor --base is given, so an explicit ref spawns no git process
// to detect a base branch it would discard.
func baseRef(since, base string, detect func() string) string {
	switch {
	case since != "":
		return since
	case base != "":
		return base
	}
	if detected := detect(); detected != "" {
		return detected
	}
	return "main"
}

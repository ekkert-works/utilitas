package bootstrap

import "strings"

// ModulePrefixFromRemote turns a git remote URL into a Go module path prefix:
// git@github.com:org/repo.git becomes github.com/org/repo.
func ModulePrefixFromRemote(remoteURL string) (string, error) {
	s := strings.TrimSuffix(remoteURL, ".git")
	if at := strings.Index(s, "@"); at != -1 {
		s = s[at+1:]
	}
	return strings.Replace(s, ":", "/", 1), nil
}

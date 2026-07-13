package bootstrap

import "strings"

// ModulePrefixFromRemote turns a git remote URL into a Go module path prefix.
// It handles the scp-like form (git@github.com:org/repo.git) and the URL form
// (https://github.com/org/repo), with or without a .git suffix, and both yield
// github.com/org/repo.
func ModulePrefixFromRemote(remoteURL string) (string, error) {
	s := strings.TrimSuffix(remoteURL, ".git")
	if scheme := strings.Index(s, "://"); scheme != -1 {
		s = s[scheme+len("://"):]
	}
	if at := strings.Index(s, "@"); at != -1 {
		s = s[at+1:]
	}
	return strings.Replace(s, ":", "/", 1), nil
}

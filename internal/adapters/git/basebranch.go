package git

// baseBranchCandidates are the local branch names tried, in order, when
// detecting the base branch.
var baseBranchCandidates = []string{"main", "master"}

// DetectBaseBranch returns the first of the conventional base branches that
// exists locally, or an empty string when none does.
func DetectBaseBranch(repoDir string) string {
	for _, branch := range baseBranchCandidates {
		if _, err := run(repoDir, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
			return branch
		}
	}
	return ""
}

package usecases

import (
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// releaseConfig steers how a release plans across the workspace. The zero value
// plans independently from a single commit range, which covers a single-project
// workspace and an explicit --base override. byProject plans each project from its
// own range; lockstep plans one shared version across every managed project.
type releaseConfig struct {
	byProject map[string][]version.Commit
	lockstep  bool
}

// planEntries computes the version plan for a release, honoring any per-project
// ranges. Without them it plans from the single commit range, which covers the
// single-project workspace and an explicit --base override.
func planEntries(projects []project.Project, g *graph.Graph, commits []version.Commit, cfg releaseConfig) ([]version.PlanEntry, error) {
	if cfg.lockstep {
		return version.PlanLockstep(projects, commits)
	}
	if cfg.byProject != nil {
		return version.PlanIndependent(projects, g, cfg.byProject)
	}
	return version.Plan(projects, g, commits)
}

// changelogFor renders the release changelog sections, honoring per-project
// ranges. Without them it renders from the single commit range, which covers
// lockstep and the single-project workspace.
func changelogFor(projects []project.Project, entries []version.PlanEntry, commits []version.Commit, cfg releaseConfig) []version.ProjectChangelog {
	if cfg.byProject != nil {
		return version.ChangelogByRange(projects, entries, cfg.byProject)
	}
	return version.Changelog(projects, entries, commits)
}

package usecases

import (
	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// ReleaseOption refines how a release use case plans across the workspace. With
// no option a use case plans independently from the single commit range it is
// given, which is what a single-project workspace uses.
type ReleaseOption func(*releaseConfig)

type releaseConfig struct {
	byProject map[string][]version.Commit
	lockstep  bool
}

// WithPerProjectRanges plans each project from its own commit range, keyed by
// project name. This is the independent per-project baseline.
func WithPerProjectRanges(byProject map[string][]version.Commit) ReleaseOption {
	return func(c *releaseConfig) { c.byProject = byProject }
}

// WithLockstep plans one shared version across the whole workspace from the single
// commit range, bumping every managed project together.
func WithLockstep() ReleaseOption {
	return func(c *releaseConfig) { c.lockstep = true }
}

func newReleaseConfig(opts []ReleaseOption) releaseConfig {
	var cfg releaseConfig
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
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

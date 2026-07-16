package release

import (
	"io/fs"
	"path"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
)

// configFile is the per-project config the version write-back rewrites.
const configFile = "utilitas.yaml"

// packageJSONFile is the Node manifest whose version is kept in step with the
// config so npm publishes the released version.
const packageJSONFile = "package.json"

// pyprojectFile is the Python manifest whose version is kept in step with the
// config so PyPI publishes the released version.
const pyprojectFile = "pyproject.toml"

// PlanVersions computes the version plan for the managed projects, resolving the
// commit ranges from source according to the workspace's versioning mode. By
// default only opted-in projects are managed; includeAll considers every
// discovered project.
func PlanVersions(fsys fs.FS, base string, includeAll bool, source CommitSource) ([]version.PlanEntry, error) {
	projects, err := project.Managed(fsys, includeAll)
	if err != nil {
		return nil, err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return nil, err
	}
	cfg, commits, err := resolveReleaseRanges(fsys, projects, base, source)
	if err != nil {
		return nil, err
	}
	return planEntries(projects, g, commits, cfg)
}

// ApplyVersions writes each released project's Next version back to its
// utilitas.yaml and native manifest through writeFile, and returns how many files
// it wrote. Only opted-in projects are rewritten: a project that declares no
// utilitas.yaml is skipped, so a run never creates a config file and silently
// opts a project in.
func ApplyVersions(fsys fs.FS, entries []version.PlanEntry, writeFile func(path, content string) error) (int, error) {
	written := 0
	for _, e := range entries {
		if !e.Project.Configured {
			continue
		}
		if err := writeConfigVersion(fsys, e, writeFile); err != nil {
			return written, err
		}
		written++

		wrote, err := writeNativeManifest(fsys, e, writeFile)
		if err != nil {
			return written, err
		}
		if wrote {
			written++
		}
	}
	return written, nil
}

// writeNativeManifest rewrites a released project's native manifest version so the
// version its ecosystem publishes stays in step with the config. It reports
// whether a manifest was written; a project with no manifest version to sync
// writes nothing: a Go project, or a Python project whose version is dynamic.
func writeNativeManifest(fsys fs.FS, e version.PlanEntry, writeFile func(path, content string) error) (bool, error) {
	switch e.Project.Language {
	case project.Node:
		return true, writeManifestVersion(fsys, e, writeFile)
	case project.Python:
		if e.Project.DynamicVersion {
			return false, nil
		}
		return true, writePyprojectVersion(fsys, e, writeFile)
	default:
		return false, nil
	}
}

// writeConfigVersion rewrites a project's utilitas.yaml with its Next version.
func writeConfigVersion(fsys fs.FS, e version.PlanEntry, writeFile func(path, content string) error) error {
	rel := path.Join(e.Project.Root, configFile)
	existing, err := fs.ReadFile(fsys, rel)
	if err != nil {
		return err
	}
	updated, err := version.SetVersion(string(existing), e.Next)
	if err != nil {
		return err
	}
	return writeFile(rel, updated)
}

// writeManifestVersion rewrites a Node project's package.json with its Next
// version, so the version npm publishes stays in step with the config.
func writeManifestVersion(fsys fs.FS, e version.PlanEntry, writeFile func(path, content string) error) error {
	rel := path.Join(e.Project.Root, packageJSONFile)
	existing, err := fs.ReadFile(fsys, rel)
	if err != nil {
		return err
	}
	updated, err := version.SetPackageJSONVersion(string(existing), e.Next)
	if err != nil {
		return err
	}
	return writeFile(rel, updated)
}

// writePyprojectVersion rewrites a Python project's pyproject.toml with its Next
// version, so the version PyPI publishes stays in step with the config.
func writePyprojectVersion(fsys fs.FS, e version.PlanEntry, writeFile func(path, content string) error) error {
	rel := path.Join(e.Project.Root, pyprojectFile)
	existing, err := fs.ReadFile(fsys, rel)
	if err != nil {
		return err
	}
	updated, err := version.SetPyprojectVersion(string(existing), e.Next)
	if err != nil {
		return err
	}
	return writeFile(rel, updated)
}

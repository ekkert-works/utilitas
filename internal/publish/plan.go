// Package publish plans how each released project is published to its ecosystem
// registry.
package publish

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"

	"github.com/BurntSushi/toml"
	"github.com/ekkert/utilitas/internal/project"
)

// manifestFile is the Node manifest whose version an npm publish uses.
const manifestFile = "package.json"

// pyprojectFile is the Python manifest whose version a PyPI publish uses.
const pyprojectFile = "pyproject.toml"

// Kind is the publish action for a project, selected by its ecosystem.
type Kind int

const (
	// Npm publishes a Node project to the npm registry.
	Npm Kind = iota
	// Pypi publishes a Python project to the PyPI registry.
	Pypi
	// GoTag reports a Go project as already published by its pushed git tag.
	GoTag
	// Unsupported reports that publishing the project's ecosystem is not yet
	// implemented.
	Unsupported
)

// Action is what publish will do for one project.
type Action struct {
	Project project.Project
	Kind    Kind
	// Version is the package.json version an Npm action publishes. It is empty for
	// the other kinds.
	Version string
}

// Plan builds the publish action for each project, routed by ecosystem. For a
// Node project it reads the version from package.json and, when the project's
// utilitas.yaml records a version, checks the two agree, erroring on a mismatch
// so nothing is published against a disagreeing version.
func Plan(fsys fs.FS, projects []project.Project) ([]Action, error) {
	actions := make([]Action, 0, len(projects))
	for _, p := range projects {
		action, err := planProject(fsys, p)
		if err != nil {
			return nil, err
		}
		actions = append(actions, action)
	}
	return actions, nil
}

func planProject(fsys fs.FS, p project.Project) (Action, error) {
	switch p.Language {
	case project.Node:
		return planNode(fsys, p)
	case project.Python:
		return planPython(fsys, p)
	case project.Go:
		return Action{Project: p, Kind: GoTag}, nil
	default:
		return Action{Project: p, Kind: Unsupported}, nil
	}
}

func planNode(fsys fs.FS, p project.Project) (Action, error) {
	manifestVersion, err := readManifestVersion(fsys, p.Root)
	if err != nil {
		return Action{}, err
	}
	return planManifest(p, Npm, manifestFile, manifestVersion)
}

func planPython(fsys fs.FS, p project.Project) (Action, error) {
	// A dynamic version has no field in pyproject.toml, so there is nothing to read
	// or reconcile; the build resolves the real version at publish time.
	if p.DynamicVersion {
		return Action{Project: p, Kind: Pypi}, nil
	}
	manifestVersion, err := readPyprojectVersion(fsys, p.Root)
	if err != nil {
		return Action{}, err
	}
	return planManifest(p, Pypi, pyprojectFile, manifestVersion)
}

// planManifest builds an action publishing p at its native manifest version,
// erroring when a version recorded in utilitas.yaml disagrees with the manifest so
// nothing is published against a disagreeing version.
func planManifest(p project.Project, kind Kind, manifest, manifestVersion string) (Action, error) {
	if p.Version != "" && p.Version != manifestVersion {
		return Action{}, fmt.Errorf("%s: %s version %s does not match utilitas.yaml version %s", p.Name, manifest, manifestVersion, p.Version)
	}
	return Action{Project: p, Kind: kind, Version: manifestVersion}, nil
}

// readManifestVersion reads the version field from a Node project's package.json.
func readManifestVersion(fsys fs.FS, root string) (string, error) {
	data, err := fs.ReadFile(fsys, path.Join(root, manifestFile))
	if err != nil {
		return "", err
	}
	var manifest struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return "", fmt.Errorf("parse package.json: %w", err)
	}
	return manifest.Version, nil
}

// readPyprojectVersion reads the [project] version from a Python project's
// pyproject.toml.
func readPyprojectVersion(fsys fs.FS, root string) (string, error) {
	data, err := fs.ReadFile(fsys, path.Join(root, pyprojectFile))
	if err != nil {
		return "", err
	}
	var manifest struct {
		Project struct {
			Version string `toml:"version"`
		} `toml:"project"`
	}
	if err := toml.Unmarshal(data, &manifest); err != nil {
		return "", fmt.Errorf("parse pyproject.toml: %w", err)
	}
	return manifest.Project.Version, nil
}

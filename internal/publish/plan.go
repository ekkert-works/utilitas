// Package publish plans how each released project is published to its ecosystem
// registry.
package publish

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"

	"github.com/ekkert/utilitas/internal/project"
)

// manifestFile is the Node manifest whose version an npm publish uses.
const manifestFile = "package.json"

// Kind is the publish action for a project, selected by its ecosystem.
type Kind int

const (
	// Npm publishes a Node project to the npm registry.
	Npm Kind = iota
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
	if p.Version != "" && p.Version != manifestVersion {
		return Action{}, fmt.Errorf("%s: package.json version %s does not match utilitas.yaml version %s", p.Name, manifestVersion, p.Version)
	}
	return Action{Project: p, Kind: Npm, Version: manifestVersion}, nil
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

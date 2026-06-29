// Package onboarding plans the setup steps that make a repository ready for utilitas.
package onboarding

import (
	"errors"
	"io/fs"
	"strings"

	"github.com/ekkert/utilitas/internal/project"
)

const (
	cacheDir      = ".utilitas/"
	gitignorePath = ".gitignore"
)

// Action is one planned setup step. A pending action needs Content written to
// Path; a skipped action records that the step was already satisfied.
type Action struct {
	Description string
	Path        string
	Content     string
	Pending     bool
}

// Plan computes the setup actions for the workspace from its read-only state.
func Plan(fsys fs.FS, projects []project.Project) ([]Action, error) {
	gitignore, err := gitignoreAction(fsys)
	if err != nil {
		return nil, err
	}
	return []Action{gitignore}, nil
}

// gitignoreAction ensures the cache directory is ignored, preserving existing lines.
func gitignoreAction(fsys fs.FS) (Action, error) {
	content, err := readOrEmpty(fsys, gitignorePath)
	if err != nil {
		return Action{}, err
	}

	if containsLine(content, cacheDir) {
		return Action{Description: "cache dir already ignored", Path: gitignorePath}, nil
	}
	return Action{
		Description: "ignore the " + cacheDir + " cache directory",
		Path:        gitignorePath,
		Content:     appendLine(content, cacheDir),
		Pending:     true,
	}, nil
}

func readOrEmpty(fsys fs.FS, path string) (string, error) {
	data, err := fs.ReadFile(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func containsLine(content, line string) bool {
	for existing := range strings.SplitSeq(content, "\n") {
		if strings.TrimSpace(existing) == line {
			return true
		}
	}
	return false
}

func appendLine(content, line string) string {
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return content + line + "\n"
}

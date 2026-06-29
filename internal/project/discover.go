package project

import (
	"io/fs"
	"path"
	"strings"
)

// Discover walks the workspace and returns the projects it finds.
func Discover(fsys fs.FS) ([]Project, error) {
	projects := []Project{}

	err := fs.WalkDir(fsys, ".", func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() != "go.mod" {
			return nil
		}

		content, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return err
		}
		modulePath, ok := parseGoModule(string(content))
		if !ok {
			return nil
		}

		projects = append(projects, Project{
			Name:     modulePath,
			Language: Go,
			Root:     path.Dir(filePath),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return projects, nil
}

// parseGoModule returns the module path from go.mod content.
func parseGoModule(content string) (string, bool) {
	for line := range strings.SplitSeq(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "module ") {
			continue
		}
		return strings.TrimSpace(strings.TrimPrefix(line, "module")), true
	}
	return "", false
}

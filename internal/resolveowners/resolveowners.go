package resolveowners

import (
	"errors"
	"io/fs"

	"github.com/ekkert/utilitas/internal/owners"
)

// codeownersLocations are the paths searched for a CODEOWNERS file, in order.
var codeownersLocations = []string{"CODEOWNERS", ".github/CODEOWNERS", "docs/CODEOWNERS"}

// ResolveOwners reads the workspace's CODEOWNERS file and resolves the owners of
// targetPath from it.
func ResolveOwners(fsys fs.FS, targetPath string) ([]string, error) {
	content, err := readCodeowners(fsys)
	if err != nil {
		return nil, err
	}
	resolved, _ := owners.Resolve(owners.Parse(content), targetPath)
	return resolved, nil
}

func readCodeowners(fsys fs.FS) (string, error) {
	for _, location := range codeownersLocations {
		content, err := fs.ReadFile(fsys, location)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return string(content), nil
	}
	return "", errors.New("no CODEOWNERS file found")
}

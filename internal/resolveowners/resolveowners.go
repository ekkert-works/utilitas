package resolveowners

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/owners"
)

// ResolveOwners reads the workspace's CODEOWNERS file and resolves the owners of
// targetPath from it.
func ResolveOwners(fsys fs.FS, targetPath string) ([]string, error) {
	content, err := owners.Read(fsys)
	if err != nil {
		return nil, err
	}
	resolved, _ := owners.Resolve(owners.Parse(content), targetPath)
	return resolved, nil
}

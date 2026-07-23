// Package validateowners checks a workspace's CODEOWNERS file for problems.
package validateowners

import (
	"io/fs"

	"github.com/ekkert/utilitas/internal/owners"
)

// ValidateOwners reads the workspace's CODEOWNERS file and returns every problem
// the validator finds in it.
func ValidateOwners(fsys fs.FS) ([]owners.Problem, error) {
	content, err := owners.Read(fsys)
	if err != nil {
		return nil, err
	}
	return owners.Validate(content), nil
}

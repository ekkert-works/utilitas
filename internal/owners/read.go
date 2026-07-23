package owners

import (
	"errors"
	"io/fs"
)

// codeownersLocations are the paths searched for a CODEOWNERS file, in order.
var codeownersLocations = []string{"CODEOWNERS", ".github/CODEOWNERS", "docs/CODEOWNERS"}

// Read returns the content of the workspace's CODEOWNERS file, searching the
// known locations in order and returning the first that exists.
func Read(fsys fs.FS) (string, error) {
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

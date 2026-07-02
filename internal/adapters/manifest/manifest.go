// Package manifest is the outbound adapter that persists the discovered project
// list on disk, so commands can reuse it instead of walking the tree each run.
package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ekkert/utilitas/internal/project"
)

// manifestFile is the file the project list is persisted to, under the store dir.
const manifestFile = "manifest.json"

// Store persists the discovered project list as a single JSON file under dir.
type Store struct {
	dir string
}

// New returns a Store rooted at dir. The directory is created on first write.
func New(dir string) *Store {
	return &Store{dir: dir}
}

// Load returns the persisted project list. A missing or unreadable manifest is a
// miss, so the caller discovers afresh and repopulates it.
func (s *Store) Load() ([]project.Project, bool) {
	data, err := os.ReadFile(s.path())
	if err != nil {
		return nil, false
	}

	var projects []project.Project
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, false
	}
	return projects, true
}

func (s *Store) path() string {
	return filepath.Join(s.dir, manifestFile)
}

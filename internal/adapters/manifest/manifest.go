// Package manifest is the outbound adapter that persists the discovered project
// list on disk, so commands can reuse it instead of walking the tree each run.
package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/ekkert/utilitas/internal/project"
)

// manifestFile is the file the project list is persisted to, under the store dir.
const manifestFile = "manifest.json"

// Store persists the discovered project list as a single JSON file under dir.
type Store struct {
	dir       string
	created   sync.Once
	createErr error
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

// Save writes the project list, creating the store directory if needed. The
// write is atomic: it goes to a temporary file that is renamed into place, so a
// reader never sees a half-written manifest and an interrupted write leaves the
// previous one intact.
func (s *Store) Save(projects []project.Project) error {
	if err := s.ensureDir(); err != nil {
		return err
	}

	data, err := json.Marshal(projects)
	if err != nil {
		return err
	}
	return writeAtomic(s.dir, s.path(), data)
}

// ensureDir creates the store directory, at most once across all writes.
func (s *Store) ensureDir() error {
	s.created.Do(func() {
		s.createErr = os.MkdirAll(s.dir, 0o755)
	})
	return s.createErr
}

// writeAtomic writes data to a temporary file in dir and renames it onto path.
// The temporary file shares dir so the rename stays on one filesystem. It is
// removed if any step before the rename fails.
func writeAtomic(dir, path string, data []byte) error {
	tmp, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		return err
	}

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return nil
}

func (s *Store) path() string {
	return filepath.Join(s.dir, manifestFile)
}

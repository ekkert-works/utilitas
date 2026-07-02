package cli_test

import "github.com/ekkert/utilitas/internal/project"

// stubStore is an in-memory ManifestStore for the CLI handler tests. Preload
// projects with found=true to simulate a cached manifest; leave it empty to
// simulate a fresh workspace that must be scanned.
type stubStore struct {
	projects []project.Project
	found    bool
	saved    []project.Project
	didSave  bool
}

func (s *stubStore) Load() ([]project.Project, bool) { return s.projects, s.found }

func (s *stubStore) Save(projects []project.Project) error {
	s.saved = projects
	s.didSave = true
	return nil
}

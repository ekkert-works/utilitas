package project

import "io/fs"

// ManifestStore persists a discovered project list between runs. It is the
// outbound port LoadOrDiscover depends on; an adapter implements it.
type ManifestStore interface {
	// Load returns the persisted list, or found=false when there is none.
	Load() ([]Project, bool)
	// Save persists the list for a later Load.
	Save(projects []Project) error
}

// LoadOrDiscover returns the persisted project list when the store has one.
// Otherwise it discovers from fsys, saves the result, and returns it, so the
// next call is a cache hit.
func LoadOrDiscover(store ManifestStore, fsys fs.FS) ([]Project, error) {
	if cached, found := store.Load(); found {
		return cached, nil
	}

	discovered, err := Discover(fsys)
	if err != nil {
		return nil, err
	}
	if err := store.Save(discovered); err != nil {
		return nil, err
	}
	return discovered, nil
}

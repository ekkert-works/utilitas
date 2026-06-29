// Package cache is the outbound adapter that persists task results on disk.
package cache

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ekkert/utilitas/internal/task"
)

// Store persists task results as one JSON file per cache key under dir.
type Store struct {
	dir string
}

// New returns a Store rooted at dir. The directory is created on first write.
func New(dir string) *Store {
	return &Store{dir: dir}
}

// Get returns the stored result for key. A missing or unreadable entry is a miss.
func (s *Store) Get(key string) (task.Result, bool) {
	data, err := os.ReadFile(s.path(key))
	if err != nil {
		return task.Result{}, false
	}

	var result task.Result
	if err := json.Unmarshal(data, &result); err != nil {
		return task.Result{}, false
	}
	return result, true
}

// Put writes the result for key, creating the cache directory if needed.
func (s *Store) Put(key string, result task.Result) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}

	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(key), data, 0o644)
}

func (s *Store) path(key string) string {
	return filepath.Join(s.dir, key+".json")
}

// Package cache is the outbound adapter that persists task results on disk.
package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ekkert/utilitas/internal/task"
)

// Store persists task results as one JSON file per cache key under dir.
type Store struct {
	dir       string
	created   sync.Once
	createErr error
}

// New returns a Store rooted at dir. The directory is created once on first write.
func New(dir string) *Store {
	return &Store{dir: dir}
}

// ensureDir creates the cache directory, at most once across all writes.
func (s *Store) ensureDir() error {
	s.created.Do(func() {
		s.createErr = os.MkdirAll(s.dir, 0o755)
	})
	return s.createErr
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
	s.markUsed(key)
	return result, true
}

// markUsed refreshes an entry's modification time so recency tracks the last read
// as well as the last write, which is what makes eviction least-recently-used. It
// is best-effort: a failed touch never turns a hit into a miss.
func (s *Store) markUsed(key string) {
	now := time.Now()
	_ = os.Chtimes(s.path(key), now, now)
}

// Put writes the result for key, creating the cache directory if needed. The
// write is atomic: it goes to a temporary file that is renamed into place, so a
// reader never sees a half-written entry and an interrupted write leaves the
// previous entry intact.
func (s *Store) Put(key string, result task.Result) error {
	if err := s.ensureDir(); err != nil {
		return err
	}

	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return writeAtomic(s.dir, s.path(key), data)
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

func (s *Store) path(key string) string {
	return filepath.Join(s.dir, key+".json")
}

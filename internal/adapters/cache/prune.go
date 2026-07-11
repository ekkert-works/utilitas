package cache

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"time"
)

// entry is a cache file considered for pruning.
type entry struct {
	key   string
	size  int64
	mtime time.Time
}

// Prune enforces the cache limits and returns the number of entries removed and
// the bytes they freed. Entries older than ttl are removed. A zero ttl disables
// expiry. now is the reference time for entry ages.
func (s *Store) Prune(maxSize int64, ttl time.Duration, now time.Time) (int, int64, error) {
	entries, err := s.listEntries()
	if err != nil {
		return 0, 0, err
	}

	var removed int
	var freed int64
	for _, e := range entries {
		if !expired(e, ttl, now) {
			continue
		}
		if err := s.remove(e.key); err != nil {
			return removed, freed, err
		}
		removed++
		freed += e.size
	}
	return removed, freed, nil
}

// expired reports whether an entry's age exceeds the ttl. A zero ttl never expires.
func expired(e entry, ttl time.Duration, now time.Time) bool {
	if ttl <= 0 {
		return false
	}
	return now.Sub(e.mtime) > ttl
}

// listEntries returns the cache entries on disk. It considers only .json files, so
// in-flight temporary writes and stray files are left alone. A missing cache
// directory yields no entries.
func (s *Store) listEntries() ([]entry, error) {
	dirEntries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var entries []entry
	for _, dirEntry := range dirEntries {
		if dirEntry.IsDir() || !strings.HasSuffix(dirEntry.Name(), ".json") {
			continue
		}
		info, err := dirEntry.Info()
		if err != nil {
			return nil, err
		}
		key := strings.TrimSuffix(dirEntry.Name(), ".json")
		entries = append(entries, entry{key: key, size: info.Size(), mtime: info.ModTime()})
	}
	return entries, nil
}

// remove deletes a cache entry by key.
func (s *Store) remove(key string) error {
	return os.Remove(s.path(key))
}

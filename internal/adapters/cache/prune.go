package cache

import (
	"errors"
	"io/fs"
	"os"
	"slices"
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
// the bytes they freed. Entries older than ttl are removed first; then, while the
// total size still exceeds maxSize, the least-recently-used entries are removed. A
// zero ttl disables expiry and a zero maxSize disables size eviction. now is the
// reference time for entry ages.
func (s *Store) Prune(maxSize int64, ttl time.Duration, now time.Time) (int, int64, error) {
	entries, err := s.listEntries()
	if err != nil {
		return 0, 0, err
	}

	var toRemove, kept []entry
	for _, e := range entries {
		if expired(e, ttl, now) {
			toRemove = append(toRemove, e)
			continue
		}
		kept = append(kept, e)
	}
	toRemove = append(toRemove, overCapacity(kept, maxSize)...)

	var removed int
	var freed int64
	for _, e := range toRemove {
		if err := s.remove(e.key); err != nil {
			return removed, freed, err
		}
		removed++
		freed += e.size
	}
	return removed, freed, nil
}

// overCapacity returns the least-recently-used entries to remove so the remainder
// fits within maxSize. A zero maxSize disables size eviction.
func overCapacity(entries []entry, maxSize int64) []entry {
	if maxSize <= 0 {
		return nil
	}
	total := totalSize(entries)
	if total <= maxSize {
		return nil
	}

	byAge := slices.Clone(entries)
	slices.SortFunc(byAge, func(a, b entry) int { return a.mtime.Compare(b.mtime) })

	var toRemove []entry
	for _, e := range byAge {
		if total <= maxSize {
			break
		}
		toRemove = append(toRemove, e)
		total -= e.size
	}
	return toRemove
}

// totalSize sums the on-disk sizes of the entries.
func totalSize(entries []entry) int64 {
	var total int64
	for _, e := range entries {
		total += e.size
	}
	return total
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

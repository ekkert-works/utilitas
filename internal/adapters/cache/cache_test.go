package cache_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/task"
)

func TestStoreRoundTrips(t *testing.T) {
	store := cache.New(t.TempDir())
	want := task.Result{ExitCode: 2, Output: "hello\nworld"}

	require.NoError(t, store.Put("abc123", want))
	got, ok := store.Get("abc123")
	require.True(t, ok, "Get reported a miss after Put")
	assert.Equal(t, want, got)
}

func TestStoreMissReturnsFalse(t *testing.T) {
	store := cache.New(t.TempDir())

	_, ok := store.Get("absent")
	assert.False(t, ok, "Get reported a hit for an absent key")
}

func TestConcurrentOverwriteNeverYieldsAPartialRead(t *testing.T) {
	store := cache.New(t.TempDir())
	const key = "busy"
	// A payload large enough that a non-atomic write has a visible partial window.
	value := task.Result{ExitCode: 0, Output: strings.Repeat("x", 1<<15)}

	require.NoError(t, store.Put(key, value), "seed Put")

	stop := make(chan struct{})
	var writer sync.WaitGroup
	writer.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				_ = store.Put(key, value)
			}
		}
	})

	// The key always exists, so every Get must hit. A non-atomic overwrite would
	// expose a truncated file and turn a hit into a miss.
	const reads = 1000
	misses := 0
	for range reads {
		if _, ok := store.Get(key); !ok {
			misses++
		}
	}
	close(stop)
	writer.Wait()

	require.Zerof(t, misses, "Get missed %d/%d times during overwrite; cache writes are not atomic", misses, reads)
}

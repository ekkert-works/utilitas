package cache_test

import (
	"testing"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/task"
)

func TestStoreRoundTrips(t *testing.T) {
	store := cache.New(t.TempDir())
	want := task.Result{ExitCode: 2, Output: "hello\nworld"}

	if err := store.Put("abc123", want); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, ok := store.Get("abc123")
	if !ok {
		t.Fatal("Get reported a miss after Put")
	}
	if got != want {
		t.Errorf("Get = %+v, want %+v", got, want)
	}
}

func TestStoreMissReturnsFalse(t *testing.T) {
	store := cache.New(t.TempDir())

	if _, ok := store.Get("absent"); ok {
		t.Error("Get reported a hit for an absent key")
	}
}

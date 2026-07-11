package task

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHashFilesFraming pins the exact byte stream hashFiles folds into the hash,
// so a change to how files are read cannot silently change any cache key. The
// expected hash is computed independently from the documented framing: for each
// file, in WalkFiles order, its path, a separator, its content, and a separator.
func TestHashFilesFraming(t *testing.T) {
	files := []struct{ path, content string }{
		{"api/go.mod", "module example.com/api\n"},
		{"api/main.go", "package main\n"},
		{"api/util.go", "package main\n\nfunc helper() {}\n"},
	}

	fsys := fstest.MapFS{}
	for _, f := range files {
		fsys[f.path] = &fstest.MapFile{Data: []byte(f.content)}
	}

	got, err := hashFiles(fsys, "api")
	require.NoError(t, err)

	h := sha256.New()
	for _, f := range files {
		h.Write([]byte(f.path))
		h.Write([]byte(fieldSeparator))
		h.Write([]byte(f.content))
		h.Write([]byte(fieldSeparator))
	}
	want := hex.EncodeToString(h.Sum(nil))

	assert.Equal(t, want, got, "hashFiles framing changed")
}

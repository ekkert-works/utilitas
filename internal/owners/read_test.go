package owners_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/owners"
)

func TestReadReturnsFirstExistingLocation(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{
			name:  "root wins over the fallbacks",
			files: map[string]string{"CODEOWNERS": "root", ".github/CODEOWNERS": "github", "docs/CODEOWNERS": "docs"},
			want:  "root",
		},
		{
			name:  "github wins over docs when root is absent",
			files: map[string]string{".github/CODEOWNERS": "github", "docs/CODEOWNERS": "docs"},
			want:  "github",
		},
		{
			name:  "docs is used when it is the only one",
			files: map[string]string{"docs/CODEOWNERS": "docs"},
			want:  "docs",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			for path, data := range tc.files {
				fsys[path] = &fstest.MapFile{Data: []byte(data)}
			}

			content, err := owners.Read(fsys)

			require.NoError(t, err)
			assert.Equal(t, tc.want, content)
		})
	}
}

func TestReadErrorsWhenNoCodeownersExists(t *testing.T) {
	_, err := owners.Read(fstest.MapFS{})

	require.Error(t, err)
}

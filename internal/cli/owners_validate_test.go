package cli_test

import (
	"bytes"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestOwnersValidateTextListsProblems(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("/orphan/\n")},
	}

	var out bytes.Buffer
	_ = cli.RunOwnersValidate(nil, fsys, &out, false)

	assert.Contains(t, out.String(), "line 1", "should name the problem line number")
	assert.Contains(t, out.String(), "malformed", "should name the problem kind")
	assert.Contains(t, out.String(), "/orphan/", "should name the offending pattern")
}

func TestOwnersValidateTextReportsCleanFile(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*   @org/default\n")},
	}

	var out bytes.Buffer
	err := cli.RunOwnersValidate(nil, fsys, &out, false)

	require.NoError(t, err)
	assert.Contains(t, out.String(), "no CODEOWNERS problems", "a clean file should report an all-clear")
}

func TestOwnersValidateReturnsErrorWhenProblemsExist(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("/orphan/\n")},
	}

	var out bytes.Buffer
	err := cli.RunOwnersValidate(nil, fsys, &out, false)

	require.Error(t, err, "a file with problems should exit non-zero")
}

package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

func TestOwnersValidateTextListsProblems(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("/docs/   @org/docs-team\n*   @org/default\n")},
	}

	var out bytes.Buffer
	_ = cli.RunOwnersValidate(nil, fsys, &out, false)

	assert.Contains(t, out.String(), "line 1", "should name the problem line number")
	assert.Contains(t, out.String(), "shadowed", "should name the problem kind")
	assert.Contains(t, out.String(), "/docs/", "should name the offending pattern")
}

func TestOwnersValidateTextExplainsUnsupportedPattern(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("!vendor/   @org/vendor\n")},
	}

	var out bytes.Buffer
	_ = cli.RunOwnersValidate(nil, fsys, &out, false)

	assert.Contains(t, out.String(), "unsupported-pattern", "should name the problem kind")
	assert.Contains(t, out.String(), "the line is skipped", "should say the rule has no effect")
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
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*   alice\n")},
	}

	var out bytes.Buffer
	err := cli.RunOwnersValidate(nil, fsys, &out, false)

	require.Error(t, err, "a file with problems should exit non-zero")
}

func TestOwnersValidateJSONEmitsProblems(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*.go   bob\n")},
	}

	var out bytes.Buffer
	err := cli.RunOwnersValidate(nil, fsys, &out, true)
	require.Error(t, err, "a file with problems should exit non-zero in JSON mode too")

	var got struct {
		Problems []struct {
			Line    int    `json:"line"`
			Kind    string `json:"kind"`
			Pattern string `json:"pattern"`
			Owner   string `json:"owner"`
		} `json:"problems"`
	}
	require.NoErrorf(t, json.Unmarshal(out.Bytes(), &got), "output is not valid JSON\n%s", out.String())
	require.Len(t, got.Problems, 1)
	assert.Equal(t, 1, got.Problems[0].Line)
	assert.Equal(t, "invalid-owner", got.Problems[0].Kind)
	assert.Equal(t, "bob", got.Problems[0].Owner)
}

func TestOwnersValidateLogsSummary(t *testing.T) {
	fsys := fstest.MapFS{
		"CODEOWNERS": &fstest.MapFile{Data: []byte("*   @org/default\n")},
	}

	var logs, out bytes.Buffer
	require.NoError(t, cli.RunOwnersValidate(infoLogger(&logs), fsys, &out, false))

	assert.Contains(t, logs.String(), "validated CODEOWNERS", "missing the validate summary log")
	assert.Contains(t, logs.String(), "problems=", "summary should carry the problems count")
}

func TestOwnersValidateIsRegisteredSubcommand(t *testing.T) {
	cmd, _, err := cli.NewRootCommand().Find([]string{"owners", "validate"})

	require.NoError(t, err)
	assert.Equal(t, "validate", cmd.Name(), "owners validate should be wired as a subcommand of owners")
}

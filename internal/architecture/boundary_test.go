package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const modulePath = "github.com/ekkert/utilitas"

// adapterPackages are the directories under internal/ that are adapters, not
// domain. They may import frameworks and other adapters freely.
var adapterPackages = map[string]bool{
	"cli":          true,
	"adapters":     true,
	"architecture": true,
}

// forbiddenImports are packages the domain must never depend on.
var forbiddenImports = []string{
	modulePath + "/internal/cli",
	modulePath + "/internal/adapters",
	"github.com/spf13/cobra",
	"github.com/spf13/pflag",
}

// TestDomainDoesNotImportAdaptersOrFrameworks enforces the hexagonal boundary:
// dependencies point inward, so no domain package imports an adapter or a framework.
func TestDomainDoesNotImportAdaptersOrFrameworks(t *testing.T) {
	root := repoRoot(t)
	internalDir := filepath.Join(root, "internal")
	fset := token.NewFileSet()

	err := filepath.WalkDir(internalDir, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !isDomainGoFile(internalDir, filePath) {
			return nil
		}

		file, err := parser.ParseFile(fset, filePath, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			assertAllowed(t, filePath, strings.Trim(imp.Path.Value, `"`))
		}
		return nil
	})
	require.NoError(t, err)
}

func isDomainGoFile(internalDir, filePath string) bool {
	if !strings.HasSuffix(filePath, ".go") || strings.HasSuffix(filePath, "_test.go") {
		return false
	}
	rel, err := filepath.Rel(internalDir, filePath)
	if err != nil {
		return false
	}
	topDir := strings.Split(rel, string(filepath.Separator))[0]
	return !adapterPackages[topDir]
}

func assertAllowed(t *testing.T, filePath, importPath string) {
	t.Helper()
	for _, bad := range forbiddenImports {
		forbidden := importPath == bad || strings.HasPrefix(importPath, bad+"/")
		assert.Falsef(t, forbidden, "domain file %s imports forbidden package %s", filePath, importPath)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			require.Fail(t, "go.mod not found above working directory")
		}
		dir = parent
	}
}

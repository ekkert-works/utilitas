package bootstrap

// boundaryTestContent returns a standard-library-only architecture test for a
// scaffolded app, pinned to its module path. Using only the standard library
// keeps a fresh app free of test dependencies, so it builds and tests offline.
func boundaryTestContent(modulePath string) string {
	return boundaryTestHead + modulePath + boundaryTestTail
}

const boundaryTestHead = `package architecture_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// modulePath is this module's import path, the prefix of every internal package.
const modulePath = "`

const boundaryTestTail = `"

// adapterPackages are the directories under internal/ that are adapters, not
// domain. They may import frameworks and other adapters freely.
var adapterPackages = map[string]bool{
	"adapters":     true,
	"architecture": true,
}

// forbiddenImports are packages the domain must never depend on.
var forbiddenImports = []string{
	modulePath + "/internal/adapters",
}

// TestDomainDoesNotImportAdapters enforces the hexagonal boundary: dependencies
// point inward, so no domain package imports an adapter.
func TestDomainDoesNotImportAdapters(t *testing.T) {
	internalDir := filepath.Join(repoRoot(t), "internal")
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
			assertAllowed(t, filePath, strings.Trim(imp.Path.Value, "\""))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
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
		if importPath == bad || strings.HasPrefix(importPath, bad+"/") {
			t.Errorf("domain file %s imports forbidden package %s", filePath, importPath)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above working directory")
		}
		dir = parent
	}
}
`

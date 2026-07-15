// Package bootstrap plans the files that scaffold a new Go monorepo and its
// applications in a hexagonal layout.
package bootstrap

import (
	"errors"
	"fmt"
	"go/token"
	"io/fs"
	"path"
	"strings"
)

// Action is one planned file write. A pending action needs Content written to
// Path; a skipped action records that the target already exists.
type Action struct {
	Description string
	Path        string
	Content     string
	Pending     bool
}

const gitignoreContent = ".utilitas/\n"

const rootConfigContent = `# utilitas workspace configuration.

# Files that affect every project; a change to one marks all projects affected.
# global_dependencies:
#   - go.work

# Bounds for the task cache.
# cache:
#   max_size: 1GB
#   ttl: 168h
`

// PlanRepo computes the root scaffold for a new monorepo named name: the
// workspace files under name/, with goVersion written into go.work.
func PlanRepo(fsys fs.FS, name, goVersion string) ([]Action, error) {
	if name == "" || strings.Contains(name, "/") {
		return nil, fmt.Errorf("invalid repo name %q: must be a single path segment", name)
	}
	return []Action{
		fileAction(fsys, path.Join(name, "go.work"), "go workspace", "go "+goVersion+"\n"),
		fileAction(fsys, path.Join(name, "utilitas.yaml"), "workspace config", rootConfigContent),
		fileAction(fsys, path.Join(name, ".gitignore"), "ignore the cache directory", gitignoreContent),
		fileAction(fsys, path.Join(name, "README.md"), "readme", readmeContent(name)),
	}, nil
}

// fileAction plans a file write, marking it pending only when the target is
// absent so an existing file is never overwritten.
func fileAction(fsys fs.FS, filePath, description, content string) Action {
	if _, err := fs.Stat(fsys, filePath); err == nil {
		return Action{Description: description + " (exists)", Path: filePath}
	}
	return Action{Description: description, Path: filePath, Content: content, Pending: true}
}

// mainContent is the entry point and the composition root: it builds the
// adapters and passes them into the slices, then runs one. The domain never
// constructs its own dependencies; wiring happens here at the edge.
func mainContent(modulePath, name string) string {
	return `// Command ` + name + ` is the entry point and the composition root: it builds
// the adapters and passes them into the slices, then runs one.
package main

import (
	"fmt"

	"` + modulePath + `/internal/adapters"
	"` + modulePath + `/internal/greet"
)

func main() {
	greetings := adapters.NewInMemoryGreetings()
	message, err := greet.Greet("world", "hello", greetings)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(message)
}
`
}

// sliceContent is one vertical slice: a use case and the narrow outbound port it
// consumes, declared in the same package. It is the shape a new operation
// copies, so it stands alone and depends on no adapter.
const sliceContent = `// Package greet is one vertical slice: the Greet use case and the narrow port
// it consumes. A slice owns its use case and its own ports; no shared use-case
// layer sits above the slices. Replace it with your own operations.
package greet

import "fmt"

// Greetings supplies a greeting template by key. It is the outbound port this
// slice consumes; an adapter implements it. Declaring the port here, in the
// code that uses it, keeps the slice self-contained.
type Greetings interface {
	Lookup(key string) (string, error)
}

// Greet renders the template stored under key for name. It returns the port's
// error unchanged when the template is missing.
func Greet(name, key string, greetings Greetings) (string, error) {
	template, err := greetings.Lookup(key)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(template, name), nil
}
`

const usecasesDoc = `// Package usecases holds the application services that orchestrate the domain.
package usecases
`

// sliceTestContent tests the slice through its port with an in-test fake, so the
// scaffold ships a passing unit test that needs no adapter, database, or
// network. It uses only the standard library, so a fresh app has no test
// dependency.
func sliceTestContent(modulePath string) string {
	return `package greet_test

import (
	"errors"
	"testing"

	"` + modulePath + `/internal/greet"
)

// fakeGreetings is an in-test stand-in for the Greetings port, so the slice is
// exercised with no adapter behind it.
type fakeGreetings map[string]string

func (f fakeGreetings) Lookup(key string) (string, error) {
	template, ok := f[key]
	if !ok {
		return "", errors.New("not found")
	}
	return template, nil
}

func TestGreetRendersTheStoredTemplate(t *testing.T) {
	message, err := greet.Greet("world", "hello", fakeGreetings{"hello": "Hello, %s!"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if message != "Hello, world!" {
		t.Errorf("got %q, want %q", message, "Hello, world!")
	}
}

func TestGreetReturnsTheErrorWhenTheTemplateIsMissing(t *testing.T) {
	if _, err := greet.Greet("world", "absent", fakeGreetings{}); err == nil {
		t.Error("expected an error when the template is missing")
	}
}
`
}

const adaptersDoc = `// Package adapters holds the outbound adapters that talk to the outside world.
package adapters
`

// adaptersContent is an outbound adapter that implements the greet slice's
// Greetings port from an in-memory map. It satisfies the port structurally, so
// it never imports the slice, and it returns a domain-facing error the port
// promises. A real adapter would read a store and translate its failures the
// same way.
const adaptersContent = `// Package adapters holds the outbound adapters. Each implements one or more
// slices' ports; a single adapter can satisfy several slices at once. It does
// so structurally, so it never imports a slice.
package adapters

import "errors"

// ErrGreetingNotFound is the error the greet slice's Greetings port promises
// when no template is stored under a key.
var ErrGreetingNotFound = errors.New("greeting not found")

// InMemoryGreetings implements the greet slice's Greetings port from a map.
// Swap it for a real store without touching the slice.
type InMemoryGreetings struct {
	templates map[string]string
}

// NewInMemoryGreetings returns an adapter seeded with one example template.
func NewInMemoryGreetings() InMemoryGreetings {
	return InMemoryGreetings{templates: map[string]string{"hello": "Hello, %s!"}}
}

// Lookup returns the template stored under key, or ErrGreetingNotFound.
func (g InMemoryGreetings) Lookup(key string) (string, error) {
	template, ok := g.templates[key]
	if !ok {
		return "", ErrGreetingNotFound
	}
	return template, nil
}
`

// PlanApp computes the hexagonal skeleton for a Go application named name: a
// per-app module at name/ with module path modulePath and goVersion in go.mod.
func PlanApp(fsys fs.FS, name, modulePath, goVersion string) ([]Action, error) {
	if !validAppName(name) {
		return nil, fmt.Errorf("invalid app name %q: must start with a letter and reduce to a valid Go package identifier", name)
	}
	work, err := goWorkAction(fsys, name, goVersion)
	if err != nil {
		return nil, err
	}
	pkg := appPackageName(name)
	return []Action{
		fileAction(fsys, path.Join(name, "go.mod"), "go module", goModContent(modulePath, goVersion)),
		fileAction(fsys, path.Join(name, "cmd", name, "main.go"), "entry point", mainContent(modulePath, name)),
		fileAction(fsys, path.Join(name, "internal", "greet", "greet.go"), "example slice", sliceContent),
		fileAction(fsys, path.Join(name, "internal", "greet", "greet_test.go"), "example slice test", sliceTestContent(modulePath)),
		fileAction(fsys, path.Join(name, "internal", pkg, "doc.go"), "domain package", domainDoc(pkg)),
		fileAction(fsys, path.Join(name, "internal", "usecases", "doc.go"), "use cases package", usecasesDoc),
		fileAction(fsys, path.Join(name, "internal", "adapters", "adapters.go"), "adapters package", adaptersContent),
		fileAction(fsys, path.Join(name, "internal", "adapters", "doc.go"), "adapters package", adaptersDoc),
		fileAction(fsys, path.Join(name, "internal", "architecture", "boundary_test.go"), "boundary test", boundaryTestContent(modulePath)),
		fileAction(fsys, path.Join(name, "utilitas.yaml"), "project config", appConfigContent(name)),
		work,
	}, nil
}

// appPackageName derives the domain package identifier from an app directory
// name by dropping hyphens: my-service becomes myservice. The directory and
// module path keep the hyphen; the package clause cannot.
func appPackageName(name string) string {
	return strings.ReplaceAll(name, "-", "")
}

// validAppName reports whether name is usable as an app directory: it starts
// with a letter, so it is not mistaken for a flag, and drops to a valid Go
// package identifier once hyphens are removed.
func validAppName(name string) bool {
	if name == "" || name[0] == '-' {
		return false
	}
	return token.IsIdentifier(appPackageName(name))
}

// goWorkAction registers the app in the root go.work, creating the file with the
// Go version when it does not exist yet.
func goWorkAction(fsys fs.FS, name, goVersion string) (Action, error) {
	existing, err := fs.ReadFile(fsys, "go.work")
	if errors.Is(err, fs.ErrNotExist) {
		content := "go " + goVersion + "\n\n" + useDirective(name) + "\n"
		return Action{Description: "register " + name + " in go.work", Path: "go.work", Content: content, Pending: true}, nil
	}
	if err != nil {
		return Action{}, err
	}
	if containsLine(string(existing), useDirective(name)) {
		return Action{Description: name + " already registered in go.work", Path: "go.work"}, nil
	}
	return Action{
		Description: "register " + name + " in go.work",
		Path:        "go.work",
		Content:     appendLine(string(existing), useDirective(name)),
		Pending:     true,
	}, nil
}

func containsLine(content, line string) bool {
	for existing := range strings.SplitSeq(content, "\n") {
		if strings.TrimSpace(existing) == line {
			return true
		}
	}
	return false
}

func useDirective(name string) string {
	return "use ./" + name
}

// appendLine adds line to content, ensuring a trailing newline first so the new
// line stands on its own.
func appendLine(content, line string) string {
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return content + line + "\n"
}

func goModContent(modulePath, goVersion string) string {
	return "module " + modulePath + "\n\ngo " + goVersion + "\n"
}

func domainDoc(name string) string {
	return "// Package " + name + " holds the domain: business logic with no framework\n" +
		"// or I/O dependencies.\npackage " + name + "\n"
}

func appConfigContent(name string) string {
	return "name: " + name + "\ntasks:\n  build: go build ./...\n  test: go test ./...\n"
}

func readmeContent(name string) string {
	return "# " + name + `

A Go monorepo managed by utilitas.

## Add an application

    utilitas bootstrap app <name>

## Common commands

    utilitas list
    utilitas graph
    utilitas affected
    utilitas run test
`
}

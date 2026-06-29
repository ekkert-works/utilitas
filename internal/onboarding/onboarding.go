// Package onboarding plans the setup steps that make a repository ready for utilitas.
package onboarding

import (
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/task"
)

const scaffoldVersion = "0.1.0"

const (
	cacheDir      = ".utilitas/"
	gitignorePath = ".gitignore"
)

// codeownersLocations are searched, in order, to decide whether ownership is
// already configured. A new file is created at the first location.
var codeownersLocations = []string{"CODEOWNERS", ".github/CODEOWNERS", "docs/CODEOWNERS"}

const codeownersTemplate = `# CODEOWNERS - map path globs to owners. The last matching rule wins.
# Examples:
#   *        @your-org/team
#   /web/    @your-org/frontend
#   *.go     @your-org/backend
`

// Prerequisites is the environment state reported during onboarding.
type Prerequisites struct {
	GitInstalled bool
	BaseBranch   string
}

// Action is one planned setup step. A pending action needs Content written to
// Path; a skipped action records that the step was already satisfied.
type Action struct {
	Description string
	Path        string
	Content     string
	Pending     bool
}

// Plan computes the setup actions for the workspace from its read-only state.
func Plan(fsys fs.FS, projects []project.Project) ([]Action, error) {
	gitignore, err := gitignoreAction(fsys)
	if err != nil {
		return nil, err
	}

	actions := []Action{gitignore, codeownersAction(fsys)}
	for _, p := range projects {
		actions = append(actions, scaffoldAction(fsys, p))
	}
	return actions, nil
}

// Examples returns example commands to show after setup. When a project is
// known, the ownership example points at it; otherwise a generic form is used.
func Examples(projects []project.Project) []string {
	examples := []string{
		"utilitas list",
		"utilitas graph",
		"utilitas affected",
		"utilitas run test",
		"utilitas version",
	}

	if len(projects) == 0 {
		return append(examples, "utilitas owners <path>")
	}
	return append(examples, "utilitas owners "+path.Join(projects[0].Root, "<file>"))
}

// scaffoldAction writes a starter utilitas.yaml for a project that lacks one.
func scaffoldAction(fsys fs.FS, p project.Project) Action {
	configPath := path.Join(p.Root, "utilitas.yaml")
	if _, err := fs.Stat(fsys, configPath); err == nil {
		return Action{Description: p.Name + " already has utilitas.yaml", Path: configPath}
	}
	return Action{
		Description: "scaffold utilitas.yaml for " + p.Name,
		Path:        configPath,
		Content:     scaffoldContent(p),
		Pending:     true,
	}
}

func scaffoldContent(p project.Project) string {
	var b strings.Builder
	b.WriteString("name: " + p.Name + "\n")
	b.WriteString("version: " + scaffoldVersion + "\n")

	tasks := task.DefaultCommands(p.Language)
	if len(tasks) == 0 {
		return b.String()
	}

	names := make([]string, 0, len(tasks))
	for name := range tasks {
		names = append(names, name)
	}
	sort.Strings(names)

	b.WriteString("tasks:\n")
	for _, name := range names {
		b.WriteString("  " + name + ": " + tasks[name] + "\n")
	}
	return b.String()
}

// codeownersAction creates a starter CODEOWNERS unless ownership is already configured.
func codeownersAction(fsys fs.FS) Action {
	if existing, ok := findExisting(fsys, codeownersLocations); ok {
		return Action{Description: "ownership already configured in " + existing, Path: codeownersLocations[0]}
	}
	return Action{
		Description: "create a starter CODEOWNERS",
		Path:        codeownersLocations[0],
		Content:     codeownersTemplate,
		Pending:     true,
	}
}

func findExisting(fsys fs.FS, paths []string) (string, bool) {
	for _, path := range paths {
		if _, err := fs.Stat(fsys, path); err == nil {
			return path, true
		}
	}
	return "", false
}

// gitignoreAction ensures the cache directory is ignored, preserving existing lines.
func gitignoreAction(fsys fs.FS) (Action, error) {
	content, err := readOrEmpty(fsys, gitignorePath)
	if err != nil {
		return Action{}, err
	}

	if containsLine(content, cacheDir) {
		return Action{Description: "cache dir already ignored", Path: gitignorePath}, nil
	}
	return Action{
		Description: "ignore the " + cacheDir + " cache directory",
		Path:        gitignorePath,
		Content:     appendLine(content, cacheDir),
		Pending:     true,
	}, nil
}

func readOrEmpty(fsys fs.FS, path string) (string, error) {
	data, err := fs.ReadFile(fsys, path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func containsLine(content, line string) bool {
	for existing := range strings.SplitSeq(content, "\n") {
		if strings.TrimSpace(existing) == line {
			return true
		}
	}
	return false
}

func appendLine(content, line string) string {
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return content + line + "\n"
}

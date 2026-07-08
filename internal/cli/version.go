package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"path"
	"text/tabwriter"
	"time"

	"github.com/ekkert/utilitas/internal/graph"
	"github.com/ekkert/utilitas/internal/project"
	"github.com/ekkert/utilitas/internal/version"
	"github.com/spf13/cobra"
)

func init() { register(newVersionCommand) }

func newVersionCommand(a *app) *cobra.Command {
	var (
		versionJSON  bool
		versionAll   bool
		versionWrite bool
		versionBase  string
	)
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print the planned version changes from conventional commits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			mode, err := project.ReadVersioningMode(a.workspace())
			if err != nil {
				return err
			}
			commits, opts, err := resolveRelease(a.root, versionBase, mode, versionAll)
			if err != nil {
				return err
			}
			var writeConfig func(path, content string) error
			if versionWrite {
				writeConfig = a.writeFile
			}
			return RunVersion(a.logger(cmd.ErrOrStderr()), a.workspace(), commits, cmd.OutOrStdout(), versionJSON, versionAll, writeConfig, opts...)
		},
	}
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "emit JSON")
	versionCmd.Flags().BoolVar(&versionAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	versionCmd.Flags().BoolVar(&versionWrite, "write", false, "write the computed version back to each released project's utilitas.yaml")
	versionCmd.Flags().StringVar(&versionBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	return versionCmd
}

// configFile is the per-project config the version write-back rewrites.
const configFile = "utilitas.yaml"

// packageJSONFile is the Node manifest whose version is kept in step with the
// config so npm publishes the released version.
const packageJSONFile = "package.json"

// pyprojectFile is the Python manifest whose version is kept in step with the
// config so PyPI publishes the released version.
const pyprojectFile = "pyproject.toml"

// RunVersion writes the version plan implied by the given commits for the managed
// projects to out. By default only opted-in projects are managed; includeAll
// considers every discovered project. When writeConfig is non-nil, each released
// project's Next version is persisted through it to that project's utilitas.yaml.
func RunVersion(logger *slog.Logger, fsys fs.FS, commits []version.Commit, out io.Writer, asJSON, includeAll bool, writeConfig func(path, content string) error, opts ...ReleaseOption) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	projects, err := managedProjects(fsys, includeAll)
	if err != nil {
		return err
	}
	g, err := graph.Build(projects)
	if err != nil {
		return err
	}
	entries, err := planEntries(projects, g, commits, newReleaseConfig(opts))
	if err != nil {
		return err
	}
	logger.Info("planned version changes", "entries", len(entries), "durationMs", time.Since(start).Milliseconds())

	if writeConfig != nil {
		if err := persistVersions(logger, fsys, entries, writeConfig, start); err != nil {
			return err
		}
	}

	if asJSON {
		return writeVersionJSON(out, entries)
	}
	return writeVersionText(out, entries)
}

// persistVersions rewrites each released project's utilitas.yaml with its Next
// version through writeConfig. Only opted-in projects are rewritten: a project
// that declares no utilitas.yaml is skipped, so a run never creates a config
// file and silently opts a project in.
func persistVersions(logger *slog.Logger, fsys fs.FS, entries []version.PlanEntry, writeConfig func(path, content string) error, start time.Time) error {
	written := 0
	for _, e := range entries {
		if !e.Project.Configured {
			continue
		}
		if err := writeConfigVersion(fsys, e, writeConfig); err != nil {
			return err
		}
		written++

		wrote, err := writeNativeManifest(fsys, e, writeConfig)
		if err != nil {
			return err
		}
		if wrote {
			written++
		}
	}
	logger.Info("wrote versions", "files", written, "durationMs", time.Since(start).Milliseconds())
	return nil
}

// writeNativeManifest rewrites a released project's native manifest version so the
// version its ecosystem publishes stays in step with the config. It reports
// whether a manifest was written; a project whose ecosystem has no manifest to
// sync (Go) writes nothing.
func writeNativeManifest(fsys fs.FS, e version.PlanEntry, writeConfig func(path, content string) error) (bool, error) {
	switch e.Project.Language {
	case project.Node:
		return true, writeManifestVersion(fsys, e, writeConfig)
	case project.Python:
		return true, writePyprojectVersion(fsys, e, writeConfig)
	default:
		return false, nil
	}
}

// writeConfigVersion rewrites a project's utilitas.yaml with its Next version.
func writeConfigVersion(fsys fs.FS, e version.PlanEntry, writeConfig func(path, content string) error) error {
	rel := path.Join(e.Project.Root, configFile)
	existing, err := fs.ReadFile(fsys, rel)
	if err != nil {
		return err
	}
	updated, err := version.SetVersion(string(existing), e.Next)
	if err != nil {
		return err
	}
	return writeConfig(rel, updated)
}

// writeManifestVersion rewrites a Node project's package.json with its Next
// version, so the version npm publishes stays in step with the config.
func writeManifestVersion(fsys fs.FS, e version.PlanEntry, writeConfig func(path, content string) error) error {
	rel := path.Join(e.Project.Root, packageJSONFile)
	existing, err := fs.ReadFile(fsys, rel)
	if err != nil {
		return err
	}
	updated, err := version.SetPackageJSONVersion(string(existing), e.Next)
	if err != nil {
		return err
	}
	return writeConfig(rel, updated)
}

// writePyprojectVersion rewrites a Python project's pyproject.toml with its Next
// version, so the version PyPI publishes stays in step with the config.
func writePyprojectVersion(fsys fs.FS, e version.PlanEntry, writeConfig func(path, content string) error) error {
	rel := path.Join(e.Project.Root, pyprojectFile)
	existing, err := fs.ReadFile(fsys, rel)
	if err != nil {
		return err
	}
	updated, err := version.SetPyprojectVersion(string(existing), e.Next)
	if err != nil {
		return err
	}
	return writeConfig(rel, updated)
}

func writeVersionText(out io.Writer, entries []version.PlanEntry) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "PROJECT\tBUMP\tCURRENT\tNEXT")
	for _, e := range entries {
		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", e.Project.Name, e.Bump, e.Current, e.Next)
	}
	return writer.Flush()
}

// versionView is the JSON shape of a planned version change.
type versionView struct {
	Name    string `json:"name"`
	Bump    string `json:"bump"`
	Current string `json:"current"`
	Next    string `json:"next"`
}

func writeVersionJSON(out io.Writer, entries []version.PlanEntry) error {
	views := make([]versionView, len(entries))
	for i, e := range entries {
		views[i] = versionView{Name: e.Project.Name, Bump: e.Bump.String(), Current: e.Current, Next: e.Next}
	}

	encoded, err := json.MarshalIndent(views, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}

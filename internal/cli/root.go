package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/ekkert/utilitas/internal/adapters/cache"
	"github.com/ekkert/utilitas/internal/adapters/git"
	"github.com/ekkert/utilitas/internal/adapters/shell"
	"github.com/ekkert/utilitas/internal/onboarding"
)

// NewRootCommand builds the utilitas CLI.
func NewRootCommand() *cobra.Command {
	var (
		root     string
		logLevel string
	)

	rootCmd := &cobra.Command{
		Use:          "utilitas",
		Short:        "Monorepo management tool",
		SilenceUsage: true,
	}
	rootCmd.PersistentFlags().StringVar(&root, "root", ".", "workspace root directory")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "warn", "telemetry log level on stderr: debug, info, warn, error")

	var (
		listJSON bool
		listAll  bool
	)
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List the projects utilitas manages",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunList(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), cmd.OutOrStdout(), listJSON, listAll)
		},
	}
	listCmd.Flags().BoolVar(&listJSON, "json", false, "emit JSON")
	listCmd.Flags().BoolVar(&listAll, "include-unconfigured", false, "include projects without a utilitas.yaml")

	var (
		graphJSON bool
		graphAll  bool
	)
	graphCmd := &cobra.Command{
		Use:   "graph",
		Short: "Print the dependency graph as Graphviz DOT",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunGraph(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), cmd.OutOrStdout(), graphJSON, graphAll)
		},
	}
	graphCmd.Flags().BoolVar(&graphJSON, "json", false, "emit JSON")
	graphCmd.Flags().BoolVar(&graphAll, "include-unconfigured", false, "include projects without a utilitas.yaml")

	var (
		affectedJSON      bool
		affectedAll       bool
		affectedFiles       []string
		affectedCommitted   bool
		affectedStaged      bool
		affectedUncommitted bool
		base                string
		since               string
		to                  string
	)
	affectedCmd := &cobra.Command{
		Use:   "affected",
		Short: "List projects affected by changes since the base branch",
		RunE: func(cmd *cobra.Command, _ []string) error {
			changed, err := changedFiles(root, changeSourceFlags{files: affectedFiles, base: base, since: since, to: to, committed: affectedCommitted, staged: affectedStaged, uncommitted: affectedUncommitted}, cmd.InOrStdin())
			if err != nil {
				return err
			}
			return RunAffected(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), changed, cmd.OutOrStdout(), affectedJSON, affectedAll)
		},
	}
	affectedCmd.Flags().BoolVar(&affectedJSON, "json", false, "emit JSON")
	affectedCmd.Flags().BoolVar(&affectedAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	affectedCmd.Flags().StringSliceVar(&affectedFiles, "files", nil, "use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)")
	affectedCmd.Flags().StringVar(&base, "base", "", "base branch to compare against (default: the repository's main or master)")
	affectedCmd.Flags().StringVar(&since, "since", "", "compare against this ref instead of the base branch")
	affectedCmd.Flags().StringVar(&to, "to", "", "compare up to this ref instead of the working tree (a commit-to-commit diff)")
	affectedCmd.Flags().BoolVar(&affectedCommitted, "committed", false, "scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree")
	affectedCmd.Flags().BoolVar(&affectedStaged, "staged", false, "scope to changes staged in the index (compared against HEAD)")
	affectedCmd.Flags().BoolVar(&affectedUncommitted, "uncommitted", false, "scope to uncommitted changes in the working tree (compared against HEAD)")

	var (
		runJSON        bool
		runAll         bool
		runFiles       []string
		runCommitted   bool
		runStaged      bool
		runUncommitted bool
		runBase        string
		runSince       string
		runTo          string
		runJobs        int
		runTimeout     time.Duration
	)
	runCmd := &cobra.Command{
		Use:   "run <task>",
		Short: "Run a task across affected projects with caching and parallelism",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changed, err := changedFiles(root, changeSourceFlags{files: runFiles, base: runBase, since: runSince, to: runTo, committed: runCommitted, staged: runStaged, uncommitted: runUncommitted}, cmd.InOrStdin())
			if err != nil {
				return err
			}
			store := cache.New(filepath.Join(root, ".utilitas", "cache"))
			logger := newLogger(cmd.ErrOrStderr(), logLevel)
			return RunRun(cmd.Context(), logger, os.DirFS(root), changed, shell.Runner{}, store, args[0], runJobs, runTimeout, cmd.OutOrStdout(), runJSON, runAll)
		},
	}
	runCmd.Flags().BoolVar(&runJSON, "json", false, "emit JSON")
	runCmd.Flags().BoolVar(&runAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	runCmd.Flags().StringSliceVar(&runFiles, "files", nil, "use this explicit list of changed files instead of a git diff (repeat or comma-separate; - reads newline-separated paths from stdin)")
	runCmd.Flags().StringVar(&runBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	runCmd.Flags().StringVar(&runSince, "since", "", "compare against this ref instead of the base branch")
	runCmd.Flags().StringVar(&runTo, "to", "", "compare up to this ref instead of the working tree (a commit-to-commit diff)")
	runCmd.Flags().BoolVar(&runCommitted, "committed", false, "scope to changes committed on the branch (merge-base to HEAD), ignoring the working tree")
	runCmd.Flags().BoolVar(&runStaged, "staged", false, "scope to changes staged in the index (compared against HEAD)")
	runCmd.Flags().BoolVar(&runUncommitted, "uncommitted", false, "scope to uncommitted changes in the working tree (compared against HEAD)")
	runCmd.Flags().IntVar(&runJobs, "jobs", runtime.NumCPU(), "max concurrent tasks")
	runCmd.Flags().DurationVar(&runTimeout, "timeout", 0, "per-task timeout, for example 30s or 5m (0 disables it)")

	var (
		versionJSON  bool
		versionAll   bool
		versionWrite bool
		versionBase  string
		versionSince string
	)
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print the planned version changes from conventional commits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			commits, err := releaseCommits(root, versionSince, versionBase)
			if err != nil {
				return err
			}
			var writeConfig func(path, content string) error
			if versionWrite {
				writeConfig = func(rel, content string) error {
					return os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644)
				}
			}
			return RunVersion(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), commits, cmd.OutOrStdout(), versionJSON, versionAll, writeConfig)
		},
	}
	versionCmd.Flags().BoolVar(&versionJSON, "json", false, "emit JSON")
	versionCmd.Flags().BoolVar(&versionAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	versionCmd.Flags().BoolVar(&versionWrite, "write", false, "write the computed version back to each released project's utilitas.yaml")
	versionCmd.Flags().StringVar(&versionBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	versionCmd.Flags().StringVar(&versionSince, "since", "", "compare against this ref instead of the base branch")

	var (
		changelogAll   bool
		changelogBase  string
		changelogSince string
	)
	changelogCmd := &cobra.Command{
		Use:   "changelog",
		Short: "Write per-project CHANGELOG.md files from conventional commits",
		RunE: func(cmd *cobra.Command, _ []string) error {
			commits, err := releaseCommits(root, changelogSince, changelogBase)
			if err != nil {
				return err
			}
			return RunChangelog(newLogger(cmd.ErrOrStderr(), logLevel), root, commits, cmd.OutOrStdout(), changelogAll)
		},
	}
	changelogCmd.Flags().BoolVar(&changelogAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	changelogCmd.Flags().StringVar(&changelogBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	changelogCmd.Flags().StringVar(&changelogSince, "since", "", "compare against this ref instead of the base branch")

	var (
		tagAll   bool
		tagBase  string
		tagSince string
	)
	tagCmd := &cobra.Command{
		Use:   "tag",
		Short: "Create an annotated git tag for each released project",
		RunE: func(cmd *cobra.Command, _ []string) error {
			commits, err := releaseCommits(root, tagSince, tagBase)
			if err != nil {
				return err
			}
			createTag := func(name, message string) error { return git.CreateTag(root, name, message) }
			return RunTag(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), commits, createTag, cmd.OutOrStdout(), tagAll)
		},
	}
	tagCmd.Flags().BoolVar(&tagAll, "include-unconfigured", false, "include projects without a utilitas.yaml")
	tagCmd.Flags().StringVar(&tagBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	tagCmd.Flags().StringVar(&tagSince, "since", "", "compare against this ref instead of the base branch")

	var ownersJSON bool
	ownersCmd := &cobra.Command{
		Use:   "owners <path>",
		Short: "Resolve the owners of a path from CODEOWNERS",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunOwners(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), args[0], cmd.OutOrStdout(), ownersJSON)
		},
	}
	ownersCmd.Flags().BoolVar(&ownersJSON, "json", false, "emit JSON")

	var onboardingDryRun bool
	onboardingCmd := &cobra.Command{
		Use:   "onboarding",
		Short: "Set up the workspace for utilitas and show example commands",
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, gitErr := exec.LookPath("git")
			prereqs := onboarding.Prerequisites{
				GitInstalled: gitErr == nil,
				BaseBranch:   git.DetectBaseBranch(root),
			}
			return RunOnboard(root, prereqs, onboardingDryRun, cmd.OutOrStdout())
		},
	}
	onboardingCmd.Flags().BoolVar(&onboardingDryRun, "dry-run", false, "preview the setup without modifying the workspace")

	validateCmd := &cobra.Command{
		Use:   "validate",
		Short: "Check every utilitas.yaml and the dependency graph they form",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return RunValidate(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), cmd.OutOrStdout())
		},
	}

	rootCmd.AddCommand(listCmd, graphCmd, affectedCmd, runCmd, versionCmd, changelogCmd, tagCmd, ownersCmd, onboardingCmd, validateCmd)
	return rootCmd
}

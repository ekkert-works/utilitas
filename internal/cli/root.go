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
	"github.com/ekkert/utilitas/internal/version"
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
	listCmd.Flags().BoolVar(&listAll, "all", false, "include projects without a utilitas.yaml")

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
	graphCmd.Flags().BoolVar(&graphAll, "all", false, "include projects without a utilitas.yaml")

	var (
		affectedJSON bool
		affectedAll  bool
		base         string
		since        string
	)
	affectedCmd := &cobra.Command{
		Use:   "affected",
		Short: "List projects affected by changes since the base branch",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ref := baseRef(since, base, func() string { return git.DetectBaseBranch(root) })
			changed, err := git.ChangedFiles(root, ref)
			if err != nil {
				return err
			}
			return RunAffected(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), changed, cmd.OutOrStdout(), affectedJSON, affectedAll)
		},
	}
	affectedCmd.Flags().BoolVar(&affectedJSON, "json", false, "emit JSON")
	affectedCmd.Flags().BoolVar(&affectedAll, "all", false, "include projects without a utilitas.yaml")
	affectedCmd.Flags().StringVar(&base, "base", "", "base branch to compare against (default: the repository's main or master)")
	affectedCmd.Flags().StringVar(&since, "since", "", "compare against this ref instead of the base branch")

	var (
		runJSON    bool
		runAll     bool
		runBase    string
		runSince   string
		runJobs    int
		runTimeout time.Duration
	)
	runCmd := &cobra.Command{
		Use:   "run <task>",
		Short: "Run a task across affected projects with caching and parallelism",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref := baseRef(runSince, runBase, func() string { return git.DetectBaseBranch(root) })
			changed, err := git.ChangedFiles(root, ref)
			if err != nil {
				return err
			}
			store := cache.New(filepath.Join(root, ".utilitas", "cache"))
			logger := newLogger(cmd.ErrOrStderr(), logLevel)
			return RunRun(cmd.Context(), logger, os.DirFS(root), changed, shell.Runner{}, store, args[0], runJobs, runTimeout, cmd.OutOrStdout(), runJSON, runAll)
		},
	}
	runCmd.Flags().BoolVar(&runJSON, "json", false, "emit JSON")
	runCmd.Flags().BoolVar(&runAll, "all", false, "include projects without a utilitas.yaml")
	runCmd.Flags().StringVar(&runBase, "base", "", "base branch to compare against (default: the repository's main or master)")
	runCmd.Flags().StringVar(&runSince, "since", "", "compare against this ref instead of the base branch")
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
			ref := baseRef(versionSince, versionBase, func() string { return git.DetectBaseBranch(root) })
			gitCommits, err := git.Commits(root, ref)
			if err != nil {
				return err
			}
			commits := make([]version.Commit, len(gitCommits))
			for i, c := range gitCommits {
				commits[i] = version.Commit{Subject: c.Subject, Body: c.Body, Files: c.Files}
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
	versionCmd.Flags().BoolVar(&versionAll, "all", false, "include projects without a utilitas.yaml")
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
			ref := baseRef(changelogSince, changelogBase, func() string { return git.DetectBaseBranch(root) })
			gitCommits, err := git.Commits(root, ref)
			if err != nil {
				return err
			}
			commits := make([]version.Commit, len(gitCommits))
			for i, c := range gitCommits {
				commits[i] = version.Commit{Subject: c.Subject, Body: c.Body, Files: c.Files}
			}
			return RunChangelog(newLogger(cmd.ErrOrStderr(), logLevel), root, commits, cmd.OutOrStdout(), changelogAll)
		},
	}
	changelogCmd.Flags().BoolVar(&changelogAll, "all", false, "include projects without a utilitas.yaml")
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
			ref := baseRef(tagSince, tagBase, func() string { return git.DetectBaseBranch(root) })
			gitCommits, err := git.Commits(root, ref)
			if err != nil {
				return err
			}
			commits := make([]version.Commit, len(gitCommits))
			for i, c := range gitCommits {
				commits[i] = version.Commit{Subject: c.Subject, Body: c.Body, Files: c.Files}
			}
			createTag := func(name, message string) error { return git.CreateTag(root, name, message) }
			return RunTag(newLogger(cmd.ErrOrStderr(), logLevel), os.DirFS(root), commits, createTag, cmd.OutOrStdout(), tagAll)
		},
	}
	tagCmd.Flags().BoolVar(&tagAll, "all", false, "include projects without a utilitas.yaml")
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

	rootCmd.AddCommand(listCmd, graphCmd, affectedCmd, runCmd, versionCmd, changelogCmd, tagCmd, ownersCmd, onboardingCmd)
	return rootCmd
}

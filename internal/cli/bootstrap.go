package cli

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/ekkert/utilitas/internal/adapters/git"
	"github.com/ekkert/utilitas/internal/bootstrap"
	"github.com/ekkert/utilitas/internal/usecases"
	"github.com/spf13/cobra"
)

func init() { register(newBootstrapCommand) }

func newBootstrapCommand(a *app) *cobra.Command {
	bootstrapCmd := &cobra.Command{
		Use:   "bootstrap",
		Short: "Scaffold a hexagonal Go monorepo or an application within one",
	}
	bootstrapCmd.AddCommand(newBootstrapRepoCommand(a))
	bootstrapCmd.AddCommand(newBootstrapAppCommand(a))
	return bootstrapCmd
}

func newBootstrapRepoCommand(a *app) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "repo <name>",
		Short: "Scaffold the root of a new monorepo",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunBootstrapRepo(a.root, args[0], currentGoVersion(), dryRun, cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "preview the scaffold without writing files")
	return cmd
}

func newBootstrapAppCommand(a *app) *cobra.Command {
	var (
		dryRun bool
		module string
	)
	cmd := &cobra.Command{
		Use:   "app <name>",
		Short: "Scaffold a Go application in hexagonal layout",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			modulePath, err := resolveModulePath(name, module, func() (string, bool, error) {
				return git.RemoteURL(a.root)
			})
			if err != nil {
				return err
			}
			return RunBootstrapApp(a.root, name, modulePath, currentGoVersion(), dryRun, cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "preview the scaffold without writing files")
	cmd.Flags().StringVar(&module, "module", "", "module path prefix (default: derived from the origin git remote)")
	return cmd
}

// currentGoVersion is the version of the Go toolchain running utilitas, written
// into a scaffolded go.mod and go.work.
func currentGoVersion() string {
	return strings.TrimPrefix(runtime.Version(), "go")
}

// resolveModulePath resolves the module path for an app named name. An explicit
// --module prefix wins; otherwise the prefix is derived from the origin git
// remote. It errors when neither is available. The app name is the final path
// segment in both cases.
func resolveModulePath(name, moduleFlag string, originRemote func() (string, bool, error)) (string, error) {
	prefix := moduleFlag
	if prefix == "" {
		url, found, err := originRemote()
		if err != nil {
			return "", err
		}
		if !found {
			return "", fmt.Errorf("no origin git remote to derive a module path for %q; set one or pass --module", name)
		}
		prefix, err = bootstrap.ModulePrefixFromRemote(url)
		if err != nil {
			return "", err
		}
	}
	return prefix + "/" + name, nil
}

// RunBootstrapRepo scaffolds a new monorepo named name under root: it writes the
// pending root files and reports what it did. It never overwrites an existing
// file. goVersion is written into go.work.
func RunBootstrapRepo(root, name, goVersion string, dryRun bool, out io.Writer) error {
	actions, err := usecases.BootstrapRepo(os.DirFS(root), name, goVersion)
	if err != nil {
		return err
	}
	return applyBootstrap(out, root, actions, dryRun)
}

// RunBootstrapApp scaffolds a Go application named name under root with module
// path modulePath: it writes the hexagonal skeleton, registers the app in the
// root go.work, and reports what it did. It never overwrites an existing file.
func RunBootstrapApp(root, name, modulePath, goVersion string, dryRun bool, out io.Writer) error {
	actions, err := usecases.BootstrapApp(os.DirFS(root), name, modulePath, goVersion)
	if err != nil {
		return err
	}
	return applyBootstrap(out, root, actions, dryRun)
}

func applyBootstrap(out io.Writer, root string, actions []bootstrap.Action, dryRun bool) error {
	for _, action := range actions {
		switch {
		case !action.Pending:
			fmt.Fprintf(out, "  skip    %s (%s)\n", action.Description, action.Path)
		case dryRun:
			fmt.Fprintf(out, "  plan    %s (%s)\n", action.Description, action.Path)
		default:
			if err := writeUnder(root, action.Path, action.Content); err != nil {
				return err
			}
			fmt.Fprintf(out, "  create  %s (%s)\n", action.Description, action.Path)
		}
	}
	return nil
}

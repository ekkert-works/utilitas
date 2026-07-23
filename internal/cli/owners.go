package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/resolveowners"
	"github.com/spf13/cobra"
)

func init() { register(newOwnersCommand) }

func newOwnersCommand(a *app) *cobra.Command {
	var ownersJSON bool
	ownersCmd := &cobra.Command{
		Use:   "owners <path>",
		Short: "Resolve the owners of a path from CODEOWNERS",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunOwners(a.logger(cmd.ErrOrStderr()), a.workspace(), args[0], cmd.OutOrStdout(), ownersJSON)
		},
	}
	ownersCmd.Flags().BoolVar(&ownersJSON, "json", false, "emit JSON")
	ownersCmd.AddCommand(newOwnersValidateCommand(a))
	return ownersCmd
}

// RunOwners resolves the owners of targetPath from the workspace's CODEOWNERS
// file and writes them to out.
func RunOwners(logger *slog.Logger, fsys fs.FS, targetPath string, out io.Writer, asJSON bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	resolved, err := resolveowners.ResolveOwners(fsys, targetPath)
	if err != nil {
		return err
	}
	logger.Info("resolved owners", "path", targetPath, "owners", len(resolved), "durationMs", time.Since(start).Milliseconds())
	if asJSON {
		return writeOwnersJSON(out, targetPath, resolved)
	}
	return writeOwnersText(out, targetPath, resolved)
}

func writeOwnersText(out io.Writer, targetPath string, resolved []string) error {
	if len(resolved) == 0 {
		_, err := fmt.Fprintf(out, "%s\tno owners\n", targetPath)
		return err
	}
	_, err := fmt.Fprintf(out, "%s\t%s\n", targetPath, strings.Join(resolved, " "))
	return err
}

// ownersView is the JSON shape of a resolved-owners query.
type ownersView struct {
	Path   string   `json:"path"`
	Owners []string `json:"owners"`
}

func writeOwnersJSON(out io.Writer, targetPath string, resolved []string) error {
	if resolved == nil {
		resolved = []string{}
	}
	encoded, err := json.MarshalIndent(ownersView{Path: targetPath, Owners: resolved}, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}

package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/ekkert/utilitas/internal/owners"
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
	return ownersCmd
}

// codeownersLocations are the paths searched for a CODEOWNERS file, in order.
var codeownersLocations = []string{"CODEOWNERS", ".github/CODEOWNERS", "docs/CODEOWNERS"}

// RunOwners resolves the owners of targetPath from the workspace's CODEOWNERS
// file and writes them to out.
func RunOwners(logger *slog.Logger, fsys fs.FS, targetPath string, out io.Writer, asJSON bool) error {
	logger = loggerOrDiscard(logger)
	start := time.Now()

	content, err := readCodeowners(fsys)
	if err != nil {
		return err
	}

	resolved, _ := owners.Resolve(owners.Parse(content), targetPath)
	logger.Info("resolved owners", "path", targetPath, "owners", len(resolved), "durationMs", time.Since(start).Milliseconds())
	if asJSON {
		return writeOwnersJSON(out, targetPath, resolved)
	}
	return writeOwnersText(out, targetPath, resolved)
}

func readCodeowners(fsys fs.FS) (string, error) {
	for _, location := range codeownersLocations {
		content, err := fs.ReadFile(fsys, location)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return string(content), nil
	}
	return "", errors.New("no CODEOWNERS file found")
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

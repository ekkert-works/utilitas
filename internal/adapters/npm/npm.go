// Package npm is the outbound adapter that publishes a Node project to the npm
// registry by shelling out to the npm binary.
package npm

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/ekkert/utilitas/internal/project"
)

// Publisher publishes Node projects to the npm registry. It satisfies the
// publish.Publisher port.
type Publisher struct{}

// Publish runs `npm publish` in the project's directory. npm reads the version
// from package.json, which the release keeps in step with the project's version.
// Authentication comes from npm's own configuration (.npmrc, NPM_TOKEN). A
// non-zero exit is returned as an error carrying npm's output. It returns the
// version it was given, the one npm read from package.json.
func (Publisher) Publish(p project.Project, version string) (string, error) {
	cmd := exec.Command("npm", "publish")
	cmd.Dir = p.Root
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("npm publish %s@%s: %w: %s", p.Name, version, err, strings.TrimSpace(string(out)))
	}
	return version, nil
}

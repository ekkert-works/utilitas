package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ekkert/utilitas/internal/cli"
)

// TestBootstrappedAppCompilesAndPassesItsBoundaryTest is the smoke check for the
// scaffold: a freshly bootstrapped app must build and pass its own boundary test
// with no external dependencies. It runs the go toolchain against the generated
// module, so it is skipped where go is unavailable.
func TestBootstrappedAppCompilesAndPassesItsBoundaryTest(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain not available")
	}

	dir := t.TempDir()
	goVersion := strings.TrimPrefix(runtime.Version(), "go")

	var out bytes.Buffer
	require.NoError(t, cli.RunBootstrapApp(dir, "payments", "example.com/demo/payments", goVersion, false, &out))

	appDir := filepath.Join(dir, "payments")
	for _, args := range [][]string{{"build", "./..."}, {"test", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = appDir
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off")
		combined, err := cmd.CombinedOutput()
		require.NoErrorf(t, err, "go %s failed in the scaffolded app:\n%s", strings.Join(args, " "), combined)
	}
}

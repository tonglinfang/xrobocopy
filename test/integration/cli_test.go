//go:build integration
// +build integration

package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIIntegrationVersion(t *testing.T) {
	binary := buildCLI(t)
	defer os.Remove(binary)

	cmd := exec.Command(binary, "version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("version command failed: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "xrobocopy version") {
		t.Fatalf("unexpected version output: %s", output)
	}
}

func buildCLI(t *testing.T) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "xrobocopy")
	build := exec.Command("go", "build", "-o", binary, "./cmd/xrobocopy")
	build.Dir = filepath.Join("..", "..")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("failed to build CLI: %v\nOutput: %s", err, output)
	}

	return binary
}

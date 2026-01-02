//go:build e2e
// +build e2e

package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIBannerE2E(t *testing.T) {
	binary := buildCLI(t)
	defer os.Remove(binary)

	cmd := exec.Command(binary, "banner")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("banner command failed: %v\nOutput: %s", err, output)
	}

	if !strings.Contains(string(output), "Version") {
		t.Fatalf("unexpected banner output: %s", output)
	}
}

func buildCLI(t *testing.T) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "xrobocopy")
	build := exec.Command("go", "build", "-o", binary, "./cmd/xrobocopy")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("failed to build CLI: %v\nOutput: %s", err, output)
	}

	return binary
}

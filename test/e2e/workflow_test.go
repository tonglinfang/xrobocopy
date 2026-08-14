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

	if !strings.Contains(string(output), "xrobocopy v") {
		t.Fatalf("unexpected banner output: %s", output)
	}
}

func TestRobocopyMTArgumentE2E(t *testing.T) {
	binary := buildCLI(t)
	defer os.Remove(binary)

	tmpDir := t.TempDir()
	source := filepath.Join(tmpDir, "source")
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "file.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(binary, source, filepath.Join(tmpDir, "destination"), "/MT:8", "/L", "--progress=quiet", "--quiet")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Robocopy-style command failed: %v\nOutput: %s", err, output)
	}
	if !strings.Contains(string(output), "Total files: 1") {
		t.Fatalf("Robocopy-style /MT was treated as a file pattern: %s", output)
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

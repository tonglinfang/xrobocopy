package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}
	os.Stdout = w

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("failed to close writer: %v", err)
	}
	os.Stdout = origStdout

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatalf("failed to read stdout: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("failed to close reader: %v", err)
	}

	return buf.String()
}

func TestVersionCommandOutput(t *testing.T) {
	SetVersionInfo("1.2.3", "abc123", "2025-01-01", "Tester", "MIT")

	out := captureStdout(t, func() {
		versionCmd.Run(versionCmd, nil)
	})

	if !strings.Contains(out, "xrobocopy version 1.2.3") {
		t.Fatalf("expected version line in output, got: %q", out)
	}
	if !strings.Contains(out, "commit: abc123") {
		t.Fatalf("expected commit line in output, got: %q", out)
	}
	if !strings.Contains(out, "built:  2025-01-01") {
		t.Fatalf("expected build date line in output, got: %q", out)
	}
	if !strings.Contains(out, "author: Tester") {
		t.Fatalf("expected author line in output, got: %q", out)
	}
}

func TestBannerOutput(t *testing.T) {
	SetVersionInfo("9.9.9", "deadbeef", "2026-02-02", "Banner Tester", "Apache-2.0")

	out := captureStdout(t, func() {
		printBanner()
	})

	// Banner outputs single-line format: "xrobocopy v9.9.9 | Author: Banner Tester | License: Apache-2.0"
	if !strings.Contains(out, "v9.9.9") {
		t.Fatalf("expected version in output, got: %q", out)
	}
	if !strings.Contains(out, "Banner Tester") {
		t.Fatalf("expected author in output, got: %q", out)
	}
	if !strings.Contains(out, "Apache-2.0") {
		t.Fatalf("expected license in output, got: %q", out)
	}
}

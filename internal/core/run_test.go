package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRunCopyDryRunDoesNotCreateResumeDatabase(t *testing.T) {
	tmpDir := t.TempDir()
	source := filepath.Join(tmpDir, "source")
	if err := os.Mkdir(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "file.txt"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	config := DefaultConfig()
	config.Source = source
	config.Dest = filepath.Join(tmpDir, "destination")
	config.ResumeDB = filepath.Join(tmpDir, "state", "resume.db")
	config.DryRun = true
	config.Progress = ProgressQuiet

	if err := RunCopy(context.Background(), config); err != nil {
		t.Fatalf("RunCopy() error = %v", err)
	}
	if _, err := os.Stat(config.ResumeDB); !os.IsNotExist(err) {
		t.Fatalf("dry run created resume database; Stat() error = %v", err)
	}
	if _, err := os.Stat(config.Dest); !os.IsNotExist(err) {
		t.Fatalf("dry run created destination; Stat() error = %v", err)
	}
}

package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRunCopyLimitsWorkersToPendingFiles(t *testing.T) {
	tmpDir := t.TempDir()
	source := filepath.Join(tmpDir, "source.txt")
	destination := filepath.Join(tmpDir, "destination")
	if err := os.WriteFile(source, []byte("small file"), 0o644); err != nil {
		t.Fatal(err)
	}

	config := DefaultConfig()
	config.Source = source
	config.Dest = destination
	config.Workers = smallWorkerThreshold + 1
	config.AdaptiveMode = false
	config.Verify = VerifyNone
	config.Progress = ProgressQuiet
	config.ResumeDB = filepath.Join(tmpDir, "state.db")

	start := time.Now()
	if err := RunCopy(context.Background(), config); err != nil {
		t.Fatalf("RunCopy() error = %v", err)
	}
	if elapsed := time.Since(start); elapsed >= workerBatchDelay {
		t.Fatalf("one-file copy took %v; worker warm-up delay was not avoided", elapsed)
	}
}

func TestWorkerPoolExecuteReturnsCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	pool := &WorkerPool{logger: NewLogger(LogLevelInfo)}
	err := pool.Execute(ctx, []*FileTask{{RelativePath: "pending"}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute() error = %v, want context.Canceled", err)
	}
}

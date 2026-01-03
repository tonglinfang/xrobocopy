package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileLockManager(t *testing.T) {
	tmpDir := t.TempDir()
	logger := NewLogger(LogLevelDebug)
	flm := NewFileLockManager(logger)

	testFile := filepath.Join(tmpDir, "test.txt")
	lockFile := testFile + ".xrobocopy.lock"

	// 1. Test Lock creation
	err := flm.Lock(testFile)
	if err != nil {
		t.Fatalf("Lock failed: %v", err)
	}

	if !flm.IsLocked(testFile) {
		t.Error("IsLocked returned false after Lock")
	}

	if _, err := os.Stat(lockFile); os.IsNotExist(err) {
		t.Error("Lock file was not created on disk")
	}

	// 2. Test Re-entry (TryLock behavior depends on flock impl, usually allows same process/handle? 
	// gofrs/flock usually blocks if locked by another. 
	// Since we hold the lock in this process, behavior depends. 
	// Let's test checking logic.)
	
	// 3. Test Unlock
	err = flm.Unlock(testFile)
	if err != nil {
		t.Fatalf("Unlock failed: %v", err)
	}

	if flm.IsLocked(testFile) {
		t.Error("IsLocked returned true after Unlock")
	}

	// Verify lock file removal
	if _, err := os.Stat(lockFile); !os.IsNotExist(err) {
		t.Error("Lock file was not removed after Unlock")
	}
}

func TestFileLockManager_UnlockAll(t *testing.T) {
	tmpDir := t.TempDir()
	logger := NewLogger(LogLevelDebug)
	flm := NewFileLockManager(logger)

	file1 := filepath.Join(tmpDir, "1.txt")
	file2 := filepath.Join(tmpDir, "2.txt")

	if err := flm.Lock(file1); err != nil {
		t.Fatalf("Lock 1 failed: %v", err)
	}
	if err := flm.Lock(file2); err != nil {
		t.Fatalf("Lock 2 failed: %v", err)
	}

	if !flm.IsLocked(file1) || !flm.IsLocked(file2) {
		t.Fatal("Files not locked properly")
	}

	flm.UnlockAll()

	if flm.IsLocked(file1) || flm.IsLocked(file2) {
		t.Error("Files still locked after UnlockAll")
	}
	
	if len(flm.locks) != 0 {
		t.Errorf("Lock map not empty: %d", len(flm.locks))
	}
}

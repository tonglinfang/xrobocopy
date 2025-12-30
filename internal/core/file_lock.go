package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gofrs/flock"
)

// FileLockManager manages file locks to prevent concurrent writes
type FileLockManager struct {
	locks        map[string]*flock.Flock
	mu           sync.Mutex
	logger       *Logger
	dirMutexes   map[string]*sync.Mutex
	dirMutexLock sync.Mutex
}

// NewFileLockManager creates a new file lock manager
func NewFileLockManager(logger *Logger) *FileLockManager {
	return &FileLockManager{
		locks:      make(map[string]*flock.Flock),
		logger:     logger,
		dirMutexes: make(map[string]*sync.Mutex),
	}
}

// getOrCreateDirMutex safely retrieves or creates a mutex for a directory path
func (flm *FileLockManager) getOrCreateDirMutex(dirPath string) *sync.Mutex {
	flm.dirMutexLock.Lock()
	defer flm.dirMutexLock.Unlock()

	mutex, exists := flm.dirMutexes[dirPath]
	if !exists {
		mutex = &sync.Mutex{}
		flm.dirMutexes[dirPath] = mutex
	}
	return mutex
}

// ensureLockDirExists creates a lock directory if it doesn't exist, with proper synchronization
func (flm *FileLockManager) ensureLockDirExists(dirPath string) error {
	// Get or create a mutex for this directory
	dirMutex := flm.getOrCreateDirMutex(dirPath)

	// Lock the directory mutex to prevent concurrent MkdirAll calls
	dirMutex.Lock()
	defer dirMutex.Unlock()

	// Create the directory
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return fmt.Errorf("failed to create lock directory: %w", err)
	}

	return nil
}

// Lock acquires a lock on a file
func (flm *FileLockManager) Lock(filePath string) error {
	// Create lock file path
	lockFile := filePath + ".xrobocopy.lock"

	// Ensure lock directory exists (with proper synchronization)
	lockDir := filepath.Dir(lockFile)
	if err := flm.ensureLockDirExists(lockDir); err != nil {
		return err
	}

	// Now acquire the lock manager mutex for lock map operations
	flm.mu.Lock()
	defer flm.mu.Unlock()

	// Create flock instance
	fileLock := flock.New(lockFile)

	// Try to acquire lock with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	locked, err := fileLock.TryLockContext(ctx, 100*time.Millisecond)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}

	if !locked {
		return fmt.Errorf("file is locked by another process: %s", filePath)
	}

	// Store lock
	flm.locks[filePath] = fileLock
	flm.logger.Debug("Acquired lock for: %s", filePath)

	return nil
}

// Unlock releases a lock on a file
func (flm *FileLockManager) Unlock(filePath string) error {
	flm.mu.Lock()
	defer flm.mu.Unlock()

	fileLock, exists := flm.locks[filePath]
	if !exists {
		return nil // Already unlocked
	}

	// Release lock
	if err := fileLock.Unlock(); err != nil {
		return fmt.Errorf("failed to release lock: %w", err)
	}

	// Remove lock file
	lockFile := filePath + ".xrobocopy.lock"
	if err := os.Remove(lockFile); err != nil && !os.IsNotExist(err) {
		// Log warning but don't fail - lock is already released
		flm.logger.Error("Failed to remove lock file %s: %v", lockFile, err)
	}

	// Remove from map
	delete(flm.locks, filePath)
	flm.logger.Debug("Released lock for: %s", filePath)

	return nil
}

// UnlockAll releases all locks
func (flm *FileLockManager) UnlockAll() {
	flm.mu.Lock()
	defer flm.mu.Unlock()

	for filePath, fileLock := range flm.locks {
		if err := fileLock.Unlock(); err != nil {
			flm.logger.Error("Failed to unlock %s: %v", filePath, err)
		}

		lockFile := filePath + ".xrobocopy.lock"
		if err := os.Remove(lockFile); err != nil && !os.IsNotExist(err) {
			flm.logger.Error("Failed to remove lock file %s: %v", lockFile, err)
		}
	}

	flm.locks = make(map[string]*flock.Flock)
}

// IsLocked checks if a file is currently locked
func (flm *FileLockManager) IsLocked(filePath string) bool {
	flm.mu.Lock()
	defer flm.mu.Unlock()

	_, exists := flm.locks[filePath]
	return exists
}

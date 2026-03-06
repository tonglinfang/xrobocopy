package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	bolt "go.etcd.io/bbolt"
)

const (
	// Bucket name for storing file states
	fileStateBucket = "file_states"
)

// getBucket retrieves the file state bucket from a transaction
func getBucket(tx *bolt.Tx) (*bolt.Bucket, error) {
	bucket := tx.Bucket([]byte(fileStateBucket))
	if bucket == nil {
		return nil, fmt.Errorf("bucket not found")
	}
	return bucket, nil
}

// FileState represents the resume state of a file
type FileState struct {
	RelativePath    string    `json:"relative_path"`
	Size            int64     `json:"size"`
	ModTime         time.Time `json:"mod_time"`
	CompletedChunks []bool    `json:"completed_chunks"`
	TotalChunks     int       `json:"total_chunks"`
	ChunkSize       int64     `json:"chunk_size"`
	LastUpdate      time.Time `json:"last_update"`
	Hash            string    `json:"hash,omitempty"`
}

// ResumeStore manages the persistence of file copy states
type ResumeStore struct {
	db     *bolt.DB
	logger *Logger
	mu     sync.RWMutex
}

// NewResumeStore creates a new resume store
func NewResumeStore(dbPath string, logger *Logger) (*ResumeStore, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create resume DB directory: %w", err)
	}

	// Open BoltDB database with timeout
	db, err := bolt.Open(dbPath, 0600, &bolt.Options{
		Timeout:      5 * time.Second,  // Increased timeout for production
		NoGrowSync:   false,             // Ensure data integrity
		FreelistType: bolt.FreelistArrayType, // Better for concurrent access
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open resume database: %w", err)
	}

	// Create bucket if not exists
	err = db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(fileStateBucket))
		return err
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to create bucket: %w", err)
	}

	logger.Debug("Resume store initialized: %s", dbPath)

	return &ResumeStore{
		db:     db,
		logger: logger,
	}, nil
}

// Close closes the resume store
func (rs *ResumeStore) Close() error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	if rs.db != nil {
		return rs.db.Close()
	}
	return nil
}

// Reset clears all resume state
func (rs *ResumeStore) Reset() error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	return rs.db.Update(func(tx *bolt.Tx) error {
		// Delete and recreate bucket
		if err := tx.DeleteBucket([]byte(fileStateBucket)); err != nil && err != bolt.ErrBucketNotFound {
			return err
		}
		_, err := tx.CreateBucket([]byte(fileStateBucket))
		return err
	})
}

// GetFileState retrieves the state of a file
func (rs *ResumeStore) GetFileState(relativePath string) (*FileState, error) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	var state FileState

	err := rs.db.View(func(tx *bolt.Tx) error {
		bucket, err := getBucket(tx)
		if err != nil {
			return err
		}

		data := bucket.Get([]byte(relativePath))
		if data == nil {
			return fmt.Errorf("file state not found")
		}

		return json.Unmarshal(data, &state)
	})

	if err != nil {
		return nil, err
	}

	return &state, nil
}

// SetFileState stores the state of a file
func (rs *ResumeStore) SetFileState(state *FileState) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	state.LastUpdate = time.Now()

	return rs.db.Update(func(tx *bolt.Tx) error {
		bucket, err := getBucket(tx)
		if err != nil {
			return err
		}

		data, err := json.Marshal(state)
		if err != nil {
			return fmt.Errorf("failed to marshal file state: %w", err)
		}

		return bucket.Put([]byte(state.RelativePath), data)
	})
}

// DeleteFileState removes the state of a file
func (rs *ResumeStore) DeleteFileState(relativePath string) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	return rs.db.Update(func(tx *bolt.Tx) error {
		bucket, err := getBucket(tx)
		if err != nil {
			return err
		}

		return bucket.Delete([]byte(relativePath))
	})
}

// UpdateChunkCompletion updates the completion status of a chunk
func (rs *ResumeStore) UpdateChunkCompletion(relativePath string, chunkIndex int) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	return rs.db.Update(func(tx *bolt.Tx) error {
		bucket, err := getBucket(tx)
		if err != nil {
			return err
		}

		data := bucket.Get([]byte(relativePath))
		if data == nil {
			return fmt.Errorf("file state not found")
		}

		var state FileState
		if err := json.Unmarshal(data, &state); err != nil {
			return err
		}

		// Update chunk completion
		if chunkIndex >= 0 && chunkIndex < len(state.CompletedChunks) {
			state.CompletedChunks[chunkIndex] = true
			state.LastUpdate = time.Now()
		} else {
			return fmt.Errorf("chunk index out of range: %d", chunkIndex)
		}

		// Save updated state
		newData, err := json.Marshal(&state)
		if err != nil {
			return err
		}

		return bucket.Put([]byte(relativePath), newData)
	})
}

// IsFileCompleted checks if all chunks of a file are completed
func (rs *ResumeStore) IsFileCompleted(relativePath string) (bool, error) {
	state, err := rs.GetFileState(relativePath)
	if err != nil {
		return false, err
	}

	for _, completed := range state.CompletedChunks {
		if !completed {
			return false, nil
		}
	}

	return true, nil
}

// GetIncompleteChunks returns a list of incomplete chunk indices
func (rs *ResumeStore) GetIncompleteChunks(relativePath string) ([]int, error) {
	state, err := rs.GetFileState(relativePath)
	if err != nil {
		return nil, err
	}

	var incomplete []int
	for i, completed := range state.CompletedChunks {
		if !completed {
			incomplete = append(incomplete, i)
		}
	}

	return incomplete, nil
}

// NeedsResume checks if a file needs to be resumed based on size, modTime, and chunkSize
func (rs *ResumeStore) NeedsResume(relativePath string, size int64, modTime time.Time, chunkSize int64) bool {
	state, err := rs.GetFileState(relativePath)
	if err != nil {
		// No existing state, need full copy
		return false
	}

	// If size, modification time, or chunk size changed, reset and do full copy
	if state.Size != size || !state.ModTime.Equal(modTime) || state.ChunkSize != chunkSize {
		if state.ChunkSize != chunkSize {
			rs.logger.Debug("ChunkSize changed (%d -> %d), will reset resume state: %s",
				state.ChunkSize, chunkSize, relativePath)
		} else {
			rs.logger.Debug("File changed, will reset resume state: %s", relativePath)
		}
		// Handle deletion error properly
		if err := rs.DeleteFileState(relativePath); err != nil {
			rs.logger.Error("Failed to delete resume state for %s: %v", relativePath, err)
			// Continue anyway - will attempt full copy
		}
		return false
	}

	// Check if already completed
	completed, err := rs.IsFileCompleted(relativePath)
	if err != nil {
		return false
	}

	if completed {
		rs.logger.Debug("File already completed: %s", relativePath)
		return false
	}

	// Need resume
	return true
}

// GetAllStates returns all file states (useful for reporting)
func (rs *ResumeStore) GetAllStates() ([]*FileState, error) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	var states []*FileState

	err := rs.db.View(func(tx *bolt.Tx) error {
		bucket, err := getBucket(tx)
		if err != nil {
			return err
		}

		return bucket.ForEach(func(k, v []byte) error {
			var state FileState
			if err := json.Unmarshal(v, &state); err != nil {
				return err
			}
			states = append(states, &state)
			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	return states, nil
}

// GetStats returns statistics about the resume store
func (rs *ResumeStore) GetStats() (total, completed, incomplete int, err error) {
	states, err := rs.GetAllStates()
	if err != nil {
		return 0, 0, 0, err
	}

	total = len(states)
	for _, state := range states {
		allCompleted := true
		for _, c := range state.CompletedChunks {
			if !c {
				allCompleted = false
				break
			}
		}
		if allCompleted {
			completed++
		} else {
			incomplete++
		}
	}

	return total, completed, incomplete, nil
}

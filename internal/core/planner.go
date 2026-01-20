package core

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// FileTask represents a file copy task
type FileTask struct {
	SourcePath   string
	DestPath     string
	RelativePath string
	Size         int64
	ModTime      int64
	Chunks       []ChunkTask
	IsResume     bool
}

// ChunkTask represents a chunk of a file to be copied
type ChunkTask struct {
	Index  int
	Offset int64
	Size   int64
}

// Planner is responsible for planning file copy operations
type Planner struct {
	config      *Config
	resumeStore *ResumeStore
	logger      *Logger
}

// NewPlanner creates a new planner
func NewPlanner(config *Config, resumeStore *ResumeStore, logger *Logger) *Planner {
	return &Planner{
		config:      config,
		resumeStore: resumeStore,
		logger:      logger,
	}
}

// Plan creates a list of file tasks to be executed
func (p *Planner) Plan() ([]*FileTask, error) {
	p.logger.Info("Planning file copy operations...")

	// Log filter configuration for debugging
	if len(p.config.Include) > 0 {
		p.logger.Info("Include patterns: %v", p.config.Include)
	} else {
		p.logger.Debug("Include patterns: <none> (will copy all files)")
	}
	if len(p.config.Exclude) > 0 {
		p.logger.Info("Exclude patterns: %v", p.config.Exclude)
	}

	// Check if source is a file or directory
	sourceInfo, err := os.Stat(p.config.Source)
	if err != nil {
		return nil, fmt.Errorf("failed to stat source: %w", err)
	}

	var tasks []*FileTask

	if sourceInfo.IsDir() {
		// Walk directory and collect files
		err = filepath.WalkDir(p.config.Source, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				p.logger.Error("Error walking path %s: %v", path, err)
				return err
			}

			// Skip directories
			if d.IsDir() {
				return nil
			}

			// Get file info
			info, err := d.Info()
			if err != nil {
				p.logger.Error("Failed to get file info for %s: %v", path, err)
				return nil // Continue with other files
			}

			// Calculate relative path
			relativePath, err := filepath.Rel(p.config.Source, path)
			if err != nil {
				p.logger.Error("Failed to calculate relative path for %s: %v", path, err)
				return nil
			}

			// Validate relative path to prevent directory traversal attacks
			if !isValidRelativePath(relativePath) {
				p.logger.Error("Invalid relative path detected (security): %s", relativePath)
				return nil
			}

			// Apply filters
			if !p.shouldIncludeFile(relativePath) {
				p.logger.Debug("Skipping file (filtered): %s", relativePath)
				return nil
			}

			// Create task
			task, err := p.createFileTask(path, relativePath, info)
			if err != nil {
				p.logger.Error("Failed to create task for %s: %v", path, err)
				return nil
			}

			if task != nil {
				tasks = append(tasks, task)
			}

			return nil
		})

		if err != nil {
			return nil, fmt.Errorf("failed to walk source directory: %w", err)
		}
	} else {
		// Single file copy
		relativePath := filepath.Base(p.config.Source)

		// Validate relative path
		if !isValidRelativePath(relativePath) {
			return nil, fmt.Errorf("invalid file name (security): %s", relativePath)
		}

		// Apply filters
		if !p.shouldIncludeFile(relativePath) {
			p.logger.Info("File filtered out: %s", relativePath)
			return tasks, nil
		}

		task, err := p.createFileTask(p.config.Source, relativePath, sourceInfo)
		if err != nil {
			return nil, fmt.Errorf("failed to create task: %w", err)
		}

		if task != nil {
			tasks = append(tasks, task)
		}
	}

	p.logger.Info("Planning complete: %d files to copy", len(tasks))

	// Warn if include patterns were specified but no files matched
	if len(p.config.Include) > 0 && len(tasks) == 0 {
		p.logger.Error("WARNING: No files matched the specified pattern(s): %v", p.config.Include)
		p.logger.Error("Please check if the file(s) exist in the source directory: %s", p.config.Source)
	}

	return tasks, nil
}

// createFileTask creates a file task with chunk information
func (p *Planner) createFileTask(sourcePath, relativePath string, info os.FileInfo) (*FileTask, error) {
	destPath := filepath.Join(p.config.Dest, relativePath)

	// Check if resume is needed before deciding to skip
	isResume := p.resumeStore.NeedsResume(relativePath, info.Size(), info.ModTime(), p.config.ChunkSize)

	// Check if file needs to be copied
	if !isResume && p.shouldSkipFile(destPath, info) {
		p.logger.Debug("Skipping file (already up-to-date): %s", relativePath)
		return nil, nil
	}

	task := &FileTask{
		SourcePath:   sourcePath,
		DestPath:     destPath,
		RelativePath: relativePath,
		Size:         info.Size(),
		ModTime:      info.ModTime().Unix(),
		IsResume:     isResume,
	}

	// Calculate chunks
	if isResume {
		// Verify destination file integrity before resuming
		if !p.verifyDestinationFile(destPath, info.Size()) {
			p.logger.Debug("Destination file integrity check failed for %s, will restart copy", relativePath)
			// Reset resume state and do full copy
			if err := p.resumeStore.DeleteFileState(relativePath); err != nil {
				p.logger.Error("Failed to delete resume state for %s: %v", relativePath, err)
				// Continue anyway, will do full copy
			}
			isResume = false
			task.IsResume = false
			task.Chunks = p.calculateAllChunks(info.Size())
		} else {
			// Get incomplete chunks from resume store
			incompleteChunks, err := p.resumeStore.GetIncompleteChunks(relativePath)
			if err != nil {
				p.logger.Debug("Failed to get incomplete chunks for %s, will copy all: %v", relativePath, err)
				task.Chunks = p.calculateAllChunks(info.Size())
			} else {
				task.Chunks = p.calculateSpecificChunks(info.Size(), incompleteChunks)
				p.logger.Debug("Resume copy for %s: %d chunks remaining", relativePath, len(task.Chunks))
			}
		}
	}

	if !isResume {
		// Calculate all chunks
		task.Chunks = p.calculateAllChunks(info.Size())

		// Initialize resume state
		totalChunks := len(task.Chunks)
		state := &FileState{
			RelativePath:    relativePath,
			Size:            info.Size(),
			ModTime:         info.ModTime(),
			CompletedChunks: make([]bool, totalChunks),
			TotalChunks:     totalChunks,
			ChunkSize:       p.config.ChunkSize,
		}
		if err := p.resumeStore.SetFileState(state); err != nil {
			return nil, fmt.Errorf("failed to initialize resume state: %w", err)
		}
	}

	return task, nil
}

// calculateChunks calculates chunks for a file
// If incompleteIndices is nil, calculates all chunks
// If incompleteIndices is provided, calculates only those specific chunks
func (p *Planner) calculateChunks(fileSize int64, incompleteIndices []int) []ChunkTask {
	if fileSize == 0 {
		return []ChunkTask{{Index: 0, Offset: 0, Size: 0}}
	}

	var chunks []ChunkTask
	chunkSize := p.config.ChunkSize

	// Calculate all chunks if no specific indices provided
	if incompleteIndices == nil {
		for offset := int64(0); offset < fileSize; offset += chunkSize {
			size := chunkSize
			if offset+size > fileSize {
				size = fileSize - offset
			}

			chunks = append(chunks, ChunkTask{
				Index:  len(chunks),
				Offset: offset,
				Size:   size,
			})
		}
	} else {
		// Calculate only specific chunks
		for _, index := range incompleteIndices {
			offset := int64(index) * chunkSize
			size := chunkSize
			if offset+size > fileSize {
				size = fileSize - offset
			}

			chunks = append(chunks, ChunkTask{
				Index:  index,
				Offset: offset,
				Size:   size,
			})
		}
	}

	return chunks
}

// calculateAllChunks calculates all chunks for a file (wrapper for backwards compatibility)
func (p *Planner) calculateAllChunks(fileSize int64) []ChunkTask {
	return p.calculateChunks(fileSize, nil)
}

// calculateSpecificChunks calculates specific chunks based on incomplete indices (wrapper for backwards compatibility)
func (p *Planner) calculateSpecificChunks(fileSize int64, incompleteIndices []int) []ChunkTask {
	return p.calculateChunks(fileSize, incompleteIndices)
}

// shouldIncludeFile checks if a file should be included based on filters
func (p *Planner) shouldIncludeFile(relativePath string) bool {
	fileName := filepath.Base(relativePath)

	// Check exclude patterns first
	for _, pattern := range p.config.Exclude {
		matched, err := filepath.Match(pattern, fileName)
		if err != nil {
			p.logger.Error("Invalid exclude pattern %s: %v", pattern, err)
			continue
		}
		if matched {
			p.logger.Debug("File excluded by pattern '%s': %s", pattern, relativePath)
			return false
		}
	}

	// If no include patterns, include all (that aren't excluded)
	if len(p.config.Include) == 0 {
		return true
	}

	// Check include patterns
	for _, pattern := range p.config.Include {
		matched, err := filepath.Match(pattern, fileName)
		if err != nil {
			p.logger.Error("Invalid include pattern %s: %v", pattern, err)
			continue
		}
		if matched {
			p.logger.Debug("File included by pattern '%s': %s", pattern, relativePath)
			return true
		}
	}

	p.logger.Debug("File does not match any include pattern: %s (patterns: %v)", relativePath, p.config.Include)
	return false
}

// verifyDestinationFile checks if the destination file exists and has the correct size
func (p *Planner) verifyDestinationFile(destPath string, expectedSize int64) bool {
	destInfo, err := os.Stat(destPath)
	if err != nil {
		// Destination doesn't exist or can't be accessed
		p.logger.Debug("Destination file not accessible: %v", err)
		return false
	}

	// Verify size matches
	if destInfo.Size() != expectedSize {
		p.logger.Debug("Destination file size mismatch: expected %d, got %d", expectedSize, destInfo.Size())
		return false
	}

	return true
}

// shouldSkipFile checks if a file should be skipped (already up-to-date)
func (p *Planner) shouldSkipFile(destPath string, sourceInfo os.FileInfo) bool {
	destInfo, err := os.Stat(destPath)
	if err != nil {
		// Destination doesn't exist, need to copy
		return false
	}

	// Compare size and modification time
	if destInfo.Size() != sourceInfo.Size() {
		return false
	}

	// If destination is newer or same time, skip
	if !destInfo.ModTime().Before(sourceInfo.ModTime()) {
		return true
	}

	return false
}

// GetTotalSize calculates the total size of all files in tasks
// This returns the actual file sizes, not the remaining chunk sizes,
// to ensure correct progress calculation during resume operations
func GetTotalSize(tasks []*FileTask) int64 {
	var total int64
	for _, task := range tasks {
		total += task.Size
	}
	return total
}

// GetTotalChunks calculates the total number of chunks across all tasks
func GetTotalChunks(tasks []*FileTask) int {
	var total int
	for _, task := range tasks {
		total += len(task.Chunks)
	}
	return total
}

// FormatTaskSummary returns a formatted summary of tasks
func FormatTaskSummary(tasks []*FileTask) string {
	if len(tasks) == 0 {
		return "No files to copy"
	}

	totalSize := GetTotalSize(tasks)
	totalChunks := GetTotalChunks(tasks)

	var resumeCount int
	for _, task := range tasks {
		if task.IsResume {
			resumeCount++
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Total files: %d\n", len(tasks)))
	sb.WriteString(fmt.Sprintf("Total size: %s\n", FormatSize(totalSize)))
	sb.WriteString(fmt.Sprintf("Total chunks: %d\n", totalChunks))
	if resumeCount > 0 {
		sb.WriteString(fmt.Sprintf("Resume files: %d\n", resumeCount))
	}

	return sb.String()
}

// isValidRelativePath validates a relative path to prevent directory traversal attacks
func isValidRelativePath(relativePath string) bool {
	// Check for absolute path
	if filepath.IsAbs(relativePath) {
		return false
	}

	// Check for parent directory references
	if strings.Contains(relativePath, "..") {
		return false
	}

	// Clean the path and compare with original
	// If they differ, the path contains suspicious elements
	cleaned := filepath.Clean(relativePath)
	if cleaned != relativePath && cleaned != "."+string(filepath.Separator)+relativePath {
		return false
	}

	return true
}

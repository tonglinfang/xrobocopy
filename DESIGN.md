# xrobocopy - Design Document

## 1. Overview

### Background

Windows Robocopy is a powerful file copying tool, but it has limitations in complex network environments. When transferring large files over unstable WAN/VPN connections, Robocopy often experiences:
- High throughput fluctuations during network instability
- Inefficient resumption (whole-file only, not chunk-level)
- Lack of encryption options
- Fixed retry strategies that don't adapt to network conditions

xrobocopy was created to address these limitations while maintaining Robocopy's strengths and providing a cross-platform solution.

### Goals

- **Cross-platform compatibility** - Single Go binary that runs on Windows, Linux, and macOS
- **Chunk-level resumption** - Resume interrupted transfers at the chunk level, not just file level
- **Adaptive performance** - Automatically adjust concurrency based on system performance metrics
- **Network resilience** - Intelligent retry strategies and bandwidth management for unstable networks
- **Robocopy compatibility** - Support familiar Robocopy command syntax for easy migration
- **Data integrity** - Multiple verification modes to ensure transferred data is correct

### Non-Goals

- **Real-time synchronization** - This is a copy tool, not a sync daemon
- **Bidirectional sync** - Only supports unidirectional source → destination copy
- **GUI interface** - CLI-only tool focused on automation and scripting
- **Built-in encryption** - Relies on external secure channels (TLS/SSH) rather than implementing custom crypto

## 2. Architecture

### System Components

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   CLI        │ --> │   Planner    │ --> │  Worker Pool │ --> │   Reporter   │
│   Parser     │     │              │     │              │     │              │
└──────────────┘     └──────────────┘     └──────────────┘     └──────────────┘
        │                    │                     │                     │
        │                    │                     │                     │
        │                    ↓                     ↓                     │
        │            ┌──────────────┐      ┌──────────────┐             │
        │            │ Resume Store │      │   Adaptive   │             │
        │            │   (BoltDB)   │      │   Scaler     │             │
        │            └──────────────┘      └──────────────┘             │
        │                                          ↓                     │
        │                                  ┌──────────────┐             │
        │                                  │  Disk I/O    │             │
        │                                  │  Monitor     │             │
        │                                  └──────────────┘             │
        │                                          ↓                     │
        │                                  ┌──────────────┐             │
        └──────────────────────────────────┤   Network    │─────────────┘
                                           │   Monitor    │
                                           └──────────────┘
```

### Module Descriptions

#### CLI Parser (`internal/cmd/root.go`)
- **Purpose**: Parse command-line arguments and build configuration
- **Responsibilities**:
  - Validate user input
  - Support both modern flags (`--workers`) and Robocopy syntax (`/MT`)
  - Initialize configuration with defaults
  - Handle version display
- **Dependencies**: `github.com/spf13/cobra`

#### Planner (`internal/core/planner.go`)
- **Purpose**: Scan source directory and create file copy plan
- **Responsibilities**:
  - Walk source directory tree using `filepath.WalkDir`
  - Apply include/exclude filters
  - Query Resume Store to identify completed files/chunks
  - Generate task queue with chunk-level granularity
- **Dependencies**: `os`, `path/filepath`, Resume Store

#### Worker Pool (`internal/core/worker.go`)
- **Purpose**: Execute file copy operations concurrently
- **Responsibilities**:
  - Manage worker goroutines (spawn/shutdown)
  - Distribute file tasks to workers
  - Coordinate chunk-level copying with `ReadAt`/`WriteAt`
  - Report progress to Reporter
- **Dependencies**: `sync`, `context`

#### Adaptive Scaler (`internal/core/adaptive_scaler.go`)
- **Purpose**: Dynamically adjust worker count based on system performance
- **Responsibilities**:
  - Monitor error rates, throughput, and resource utilization
  - Scale workers up when performance is good
  - Scale workers down when error rate exceeds 10% threshold
  - Provide recommended worker count to Worker Pool
- **Dependencies**: Disk I/O Monitor, Network Monitor, Statistics

#### Resume Store (`internal/core/resume_store.go`)
- **Purpose**: Persist transfer state for resumption
- **Responsibilities**:
  - Store file metadata (size, modTime) and completed chunk bitmap
  - Detect file changes (by comparing size/modTime)
  - Provide efficient lookup for partial transfers
  - Support atomic updates with batch flush
  - Generate unique database path per source/dest pair for concurrent task support
- **Dependencies**: BoltDB (embedded key-value store)
- **Concurrent Tasks**: Each source/destination pair automatically gets a unique database file (`.xrobocopy/state-{hash}.db`) based on MD5 hash of absolute paths, preventing file lock conflicts when running multiple xrobocopy instances simultaneously

#### Reporter (`internal/core/reporter.go`)
- **Purpose**: Display progress and generate summary statistics
- **Responsibilities**:
  - Render progress bars with color-coded output
  - Display real-time transfer speed and ETA
  - Generate final summary report (files copied/skipped/failed)
  - Support multiple output modes (bar, summary, quiet)
- **Dependencies**: `github.com/fatih/color` (optional)

#### Disk I/O Monitor (`internal/core/disk_io_monitor.go`)
- **Purpose**: Track disk I/O performance metrics
- **Responsibilities**:
  - Monitor read/write throughput
  - Detect I/O bottlenecks
  - Provide signals to Adaptive Scaler
- **Dependencies**: Statistics

#### Network Monitor (`internal/core/network_monitor.go`)
- **Purpose**: Track network performance for remote destinations
- **Responsibilities**:
  - Measure RTT (round-trip time)
  - Track bandwidth utilization
  - Detect network degradation
  - Provide signals to Adaptive Scaler
- **Dependencies**: Statistics

## 3. Command-Line Interface

### Synopsis

```bash
xrobocopy <source> <destination> [flags]
```

### Global Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--workers, -w` | int | 0 | Number of concurrent workers (0 = auto, enables adaptive mode) |
| `--chunk-size, -c` | string | "8MB" | Chunk size for file operations (e.g., 8MB, 16KB) |
| `--adaptive, -a` | bool | true | Enable adaptive worker scaling |
| `--resume-db` | string | ".xrobocopy/state-{hash}.db" | Resume state database path (auto-generated per source/dest pair) |
| `--resume-reset` | bool | false | Reset resume state and exit |
| `--include, -i` | []string | nil | Include file patterns (glob syntax, can specify multiple) |
| `--exclude, -e` | []string | nil | Exclude file patterns (glob syntax, can specify multiple) |
| `--retry` | int | 3 | Number of retry attempts on failure |
| `--retry-interval` | duration | 2s | Initial retry interval |
| `--retry-backoff-max` | duration | 30s | Maximum retry backoff interval |
| `--bandwidth-limit, -b` | int64 | 0 | Bandwidth limit in bytes/sec (0 = unlimited) |
| `--secure-channel` | string | "none" | Secure channel type: none, tls, ssh |
| `--verify` | string | "hash" | Verification mode: none, size, hash |
| `--dry-run` | bool | false | Show what would be copied without actually copying |
| `--log-level` | string | "info" | Log level: info, debug |
| `--progress, -p` | string | "bar" | Progress mode: bar, summary, quiet |

### Robocopy Compatibility Flags

| Robocopy Flag | xrobocopy Equivalent | Description |
|---------------|---------------------|-------------|
| `/MT[:n]` | `--workers n` or `--mt n` | Multi-threaded copy with n workers |
| `/L` | `--dry-run` or `-l` | List only (dry-run mode) |
| `/VERSION` | `--version` or `-v` | Display version information |

### Examples

#### Basic Copy
```bash
# Simple directory copy with default settings
xrobocopy /source /dest

# With adaptive mode enabled (default)
xrobocopy /source /dest --workers 0 --adaptive true
```

#### Performance Tuning
```bash
# Fixed 8 workers (disables adaptive mode)
xrobocopy /source /dest --workers 8

# Custom chunk size for large files
xrobocopy /source /dest --chunk-size 16MB

# Bandwidth limiting (100 MB/s)
xrobocopy /source /dest --bandwidth-limit 104857600
```

#### Filtering
```bash
# Include only video files
xrobocopy /source /dest --include "*.mp4" --include "*.mkv"

# Exclude temporary files
xrobocopy /source /dest --exclude "*.tmp" --exclude ".DS_Store"

# Combined include/exclude
xrobocopy /source /dest --include "*.mp4" --exclude "*_old.mp4"
```

#### Resumption
```bash
# Resume interrupted transfer (uses default resume DB)
xrobocopy /source /dest

# Use custom resume DB location
xrobocopy /source /dest --resume-db /path/to/resume.db

# Reset resume state (clears all progress)
xrobocopy /source /dest --resume-reset
```

#### Verification
```bash
# Hash verification (default)
xrobocopy /source /dest --verify hash

# Size-only verification (faster)
xrobocopy /source /dest --verify size

# No verification (fastest, not recommended)
xrobocopy /source /dest --verify none
```

#### Dry Run
```bash
# Preview what would be copied
xrobocopy /source /dest --dry-run

# Robocopy compatible syntax
xrobocopy /source /dest /L
```

#### Concurrent Task Execution
```bash
# Run multiple tasks concurrently (each uses a unique resume database)
xrobocopy /data/projects /backup/projects &
xrobocopy /data/media /backup/media &
xrobocopy /data/docs /backup/docs &
wait

# Each task automatically uses a different resume database:
# - Task 1: .xrobocopy/state-a1b2c3d4.db
# - Task 2: .xrobocopy/state-e5f6g7h8.db
# - Task 3: .xrobocopy/state-f9a0b1c2.db

# Manual resume database path still supported
xrobocopy /source /dest --resume-db /custom/path.db
```

## 4. Implementation Details

### Key Algorithms

#### Chunk-Level Resumption

Each file is divided into fixed-size chunks (default 8MB). The Resume Store maintains a bitmap of completed chunks:

```
File: large_video.mp4 (100 MB)
Chunks: 0-11 (12 chunks × 8MB + 4MB remainder)
Bitmap: [1,1,1,1,1,0,0,0,0,0,0,0]  # First 5 chunks completed
```

On resume, only incomplete chunks (6-11) are transferred, saving 40MB of redundant I/O.

#### Adaptive Worker Scaling

The Adaptive Scaler adjusts worker count based on:

1. **Error Rate**: If errors > 10%, reduce workers by 20%
2. **Throughput**: If throughput stable and error rate low, increase workers by 1
3. **Resource Limits**: Never exceed available CPU cores or memory constraints

Scaling formula:
```
If errorRate > 0.10:
    newWorkers = currentWorkers * 0.8
Else if throughputStable and errorRate < 0.05:
    newWorkers = currentWorkers + 1
Else:
    newWorkers = currentWorkers
```

#### Hash Verification

For `--verify hash` mode, each chunk is hashed during copy:

1. Read chunk from source → compute hash1
2. Write chunk to destination
3. Read chunk from destination → compute hash2
4. Compare hash1 == hash2

Uses `crypto/sha256` for cryptographic integrity or `hash/crc32` for faster checksums.

### Data Structures

#### Config (`internal/core/config.go`)
```go
type Config struct {
    Source          string
    Dest            string
    Workers         int
    ChunkSize       int64
    AdaptiveMode    bool
    ResumeDB        string
    ResumeReset     bool
    Include         []string
    Exclude         []string
    Retry           int
    RetryInterval   time.Duration
    RetryBackoffMax time.Duration
    BandwidthLimit  int64
    SecureChannel   SecureChannelType
    Verify          VerifyMode
    DryRun          bool
    LogLevel        LogLevel
    Progress        ProgressMode
}
```

#### FileTask (`internal/core/planner.go`)
```go
type FileTask struct {
    SourcePath      string
    DestPath        string
    Size            int64
    ModTime         time.Time
    Chunks          []ChunkInfo
    CompletedChunks map[int]bool  // Chunk index → completed
}
```

#### Statistics (`internal/core/statistics.go`)
```go
type Statistics struct {
    TotalFiles      int64
    CopiedFiles     int64
    SkippedFiles    int64
    FailedFiles     int64
    TotalBytes      int64
    CopiedBytes     int64
    StartTime       time.Time
    ElapsedTime     time.Duration
    CurrentSpeed    int64  // bytes/sec
}
```

### Performance Considerations

- **Memory efficiency**: Buffer pool using `sync.Pool` to reduce allocations
- **I/O optimization**: Use `ReadAt`/`WriteAt` for concurrent access without seeking
- **Goroutine safety**: Lock-free statistics updates using `atomic` operations
- **Disk scheduling**: For SSD, enable `O_DIRECT` to bypass OS cache (Linux)
- **Network buffering**: Adaptive TCP buffer sizes based on RTT measurements

## 5. Configuration

### Configuration File Format

xrobocopy currently uses command-line flags only. Future versions may support configuration files in YAML/TOML format.

### Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `XROBOCOPY_WORKERS` | Default worker count | `XROBOCOPY_WORKERS=8` |
| `XROBOCOPY_CHUNK_SIZE` | Default chunk size | `XROBOCOPY_CHUNK_SIZE=16MB` |
| `XROBOCOPY_LOG_LEVEL` | Default log level | `XROBOCOPY_LOG_LEVEL=debug` |

*Note: Environment variables are not yet implemented in current version.*

## 6. Error Handling

### Error Categories

- **User Errors**: Invalid paths, missing permissions, invalid flag values
  - Exit immediately with error message
  - Return exit code 1

- **System Errors**: Disk full, network timeout, permission denied
  - Retry with exponential backoff (up to `--retry` attempts)
  - If all retries fail, mark file as failed and continue

- **Internal Errors**: Unexpected panics, corrupted resume DB
  - Log full stack trace
  - Attempt graceful shutdown
  - Return exit code 2

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success - all files copied successfully |
| 1 | Partial failure - some files failed after retries |
| 2 | Fatal error - internal error or unrecoverable failure |

### Retry Strategy

```
Attempt 1: immediate
Attempt 2: wait retryInterval (default 2s)
Attempt 3: wait retryInterval * 2 (4s)
Attempt 4: wait retryInterval * 4 (8s)
...
Max wait: retryBackoffMax (default 30s)
```

After `--retry` attempts (default 3), the file is marked as failed and processing continues with the next file.

## 7. Testing

### Test Coverage

- **Unit tests**: Core algorithms (chunk calculation, size parsing, filtering)
- **Integration tests**: End-to-end copy with simulated interruption and resume
- **Performance tests**: Benchmark throughput on different file sizes and worker counts
- **Network tests**: Simulate high latency, packet loss using `netem` (Linux)

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...

# Run specific test
go test -run TestChunkCalculation ./internal/core

# Run benchmarks
go test -bench=. ./internal/core
```

### Test Scenarios

1. **Basic copy**: 1000 small files (< 1MB each)
2. **Large file**: Single 10GB file with interruption at 50%
3. **Pattern filtering**: Copy only `*.mp4` files from mixed directory
4. **Adaptive scaling**: Monitor worker count adjustment under varying load
5. **Network resilience**: Copy over simulated WAN with 100ms latency, 5% loss

## 8. Future Enhancements

### Planned Features

- **Configuration file support** - YAML/TOML config files for complex setups
- **Incremental sync mode** - Update only changed files (like rsync)
- **Compression** - Optional on-the-fly compression for network transfers
- **Cloud storage support** - Direct integration with S3, Azure Blob, GCS
- **Parallel verification** - Verify chunks in parallel during copy
- **Advanced filtering** - Size ranges, date ranges, regex patterns
- **Hooks/callbacks** - Execute custom scripts on events (file complete, error, etc.)
- **Metrics export** - Prometheus metrics endpoint for monitoring
- **Web UI** - Optional web interface for monitoring long-running jobs

### Under Consideration

- **Bidirectional sync** - Two-way synchronization (complex conflict resolution)
- **Delta transfer** - Only transfer changed portions of files (rsync-style)
- **Distributed mode** - Coordinate multiple xrobocopy instances for massive transfers
- **Smart routing** - Automatically choose best network path in multi-path environments

---

**Document Version**: 1.0
**Last Updated**: 2025-12-21
**Author**: Cani

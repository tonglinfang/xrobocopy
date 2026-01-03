# xrobocopy

**Version:** 1.4.4
**Author:** Cani
**License:** OpenSource

A high-performance, resumable file copy tool inspired by Windows Robocopy, written in Go.

## Features

- **Adaptive worker scaling** - Automatically adjusts concurrency based on system performance
- **Resumable transfers** - Chunk-level progress tracking with resume support after interruption
- **Concurrent task support** - Run multiple xrobocopy instances simultaneously with different source/dest pairs
- **Network optimization** - Bandwidth limiting, RTT monitoring, and intelligent retry strategies
- **Cross-platform support** - Native binaries for Windows, Linux, and macOS (amd64 & arm64)
- **Robocopy-compatible CLI** - Familiar syntax for easy migration from Windows Robocopy
- **Progress reporting** - Real-time statistics with color-coded output and progress bars
- **File verification** - Multiple verification modes (none, size, hash) for data integrity
- **Smart filtering** - Include/exclude patterns for selective copying

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/yourusername/xrobocopy.git
cd xrobocopy

# Build for all platforms (Linux/macOS)
chmod +x scripts/build.sh && scripts/build.sh

# Build for all platforms (Windows)
scripts\build.bat

# Quick build for current platform only
./scripts/quick-build.sh  # Linux/macOS
scripts\quick-build.bat   # Windows
```

### Download Binary

Download pre-built binaries for your platform:

- Windows: `xrobocopy-windows-amd64.exe` or `xrobocopy-windows-arm64.exe`
- Linux: `xrobocopy-linux-amd64` or `xrobocopy-linux-arm64`
- macOS: `xrobocopy-darwin-amd64` or `xrobocopy-darwin-arm64`

## Quick Start

### Display Version and Build Information

```bash
# Display version (short format)
xrobocopy --version
xrobocopy version

# Display complete application signature
xrobocopy banner
```

### Basic Usage

```bash
xrobocopy <source> <destination> [flags]
```

### Common Examples

```bash
# Simple directory copy with default settings (adaptive mode enabled)
xrobocopy /path/to/source /path/to/dest

# Copy with 8 concurrent workers (disables adaptive mode)
xrobocopy /path/to/source /path/to/dest --workers 8

# Copy with file pattern filtering
xrobocopy /path/to/source /path/to/dest --include "*.mp4" --exclude "*.tmp"

# Copy with bandwidth limiting (100MB/s)
xrobocopy /path/to/source /path/to/dest --bandwidth-limit 104857600

# Dry-run mode (list files without copying)
xrobocopy /path/to/source /path/to/dest --dry-run

# Resume an interrupted transfer
xrobocopy /path/to/source /path/to/dest --resume-db .xrobocopy/state.db

# Robocopy compatible syntax
xrobocopy /path/to/source /path/to/dest /MT:8  # 8 workers
xrobocopy /path/to/source /path/to/dest /L     # List only (dry-run)
```

## Usage

For complete flag reference and detailed usage:

```bash
xrobocopy --help
```

For detailed architecture and design decisions, see [DESIGN.md](DESIGN.md).

## Configuration

### Key Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--workers, -w` | 0 (auto) | Number of concurrent workers (0 enables adaptive mode) |
| `--chunk-size, -c` | 8MB | Chunk size for file operations |
| `--adaptive, -a` | true | Enable adaptive worker scaling |
| `--resume-db` | .xrobocopy/state-{hash}.db | Resume state database path (auto-generated per source/dest pair) |
| `--include, -i` | none | Include file patterns (can specify multiple) |
| `--exclude, -e` | none | Exclude file patterns (can specify multiple) |
| `--retry` | 3 | Number of retry attempts |
| `--bandwidth-limit, -b` | 0 (unlimited) | Bandwidth limit in bytes/sec |
| `--verify` | hash | Verification mode: none, size, hash |
| `--progress, -p` | bar | Progress mode: bar, summary, quiet |
| `--dry-run` | false | Show what would be copied without copying |
| `--log-level` | info | Log level: info, debug |

### Adaptive Mode

When `--workers` is set to 0 (default), xrobocopy automatically:
- Detects CPU count and sets initial worker count
- Monitors disk I/O and network performance
- Dynamically adjusts worker count based on system load
- Scales down workers when error rates exceed threshold

Specifying a fixed worker count (e.g., `--workers 8`) disables adaptive mode.

### Concurrent Task Execution

xrobocopy supports running multiple instances concurrently with different source/destination pairs. Each task automatically uses a unique resume database based on the source and destination paths:

```bash
# Task 1: Copy project files
xrobocopy /data/projects /backup/projects &

# Task 2: Copy media files (runs concurrently)
xrobocopy /data/media /backup/media &

# Task 3: Copy documents (runs concurrently)
xrobocopy /data/docs /backup/docs &

# Wait for all tasks to complete
wait
```

The resume database path is automatically generated using a hash of the source and destination paths:
- `/data/projects` → `/backup/projects` uses `.xrobocopy/state-a1b2c3d4.db`
- `/data/media` → `/backup/media` uses `.xrobocopy/state-e5f6g7h8.db`
- `/data/docs` → `/backup/docs` uses `.xrobocopy/state-f9a0b1c2.db`

**Key Benefits:**
- **Automatic Resume**: If a task is interrupted, simply re-run the same command - it will automatically find and use the same database based on the source/dest paths
- **No Manual Intervention**: You don't need to remember or specify `--resume-db` for resuming
- **Concurrent Tasks**: Different source/dest pairs get different databases, preventing lock conflicts
- **Manual Override**: You can still use `--resume-db /custom/path.db` if needed for special cases

## Building from Source

See [scripts/README.md](scripts/README.md) for detailed build instructions and troubleshooting.

### Build System

The project uses cross-platform build scripts with automatic version injection:

- **Configuration**: All build metadata (version, author, license, homepage) is centralized in `.buildinfo`
- **Commit**: Automatically obtained from `git rev-parse --short HEAD`
- **Build Date**: ISO 8601 format timestamp
- **Signature**: Build scripts automatically inject author, license, and homepage information

All binaries are output to the `bin/` directory in the project root.

### Dependency Management

If you encounter cross-platform build errors (especially when building on Windows for Linux/macOS targets), run the dependency update script:

```bash
# Linux/macOS
./scripts/fix_deps.sh

# Windows
scripts\fix_deps.bat
```

This updates critical system libraries (`golang.org/x/sys`, `golang.org/x/net`, etc.) required for cross-platform compilation.

## License

Open source project by Cani

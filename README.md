# xrobocopy

**Version:** 1.0.0
**Author:** Cani

A high-performance, resumable file copy tool inspired by Windows Robocopy, written in Go.

## Features

- **Multi-threaded copying** with configurable worker pools
- **Resumable transfers** with chunk-level progress tracking
- **Network optimization** with bandwidth limiting and RTT monitoring
- **Cross-platform** support (Windows, Linux, macOS)
- **Robocopy-compatible CLI** for easy migration
- **Progress reporting** with real-time statistics

## Installation

```bash
go build -o xrobocopy
```

## Usage

Display version information:
```bash
xrobocopy --version
xrobocopy -v
xrobocopy /VERSION
```

Copy files:
```bash
xrobocopy source destination [options]
```

For detailed usage information:
```bash
xrobocopy --help
```

## Key Optimizations in v1.0.0

- **Memory efficiency**: Buffer pool implementation reduces allocations
- **Code consolidation**: Unified chunk calculation logic
- **Extensibility**: Statistics interface for component metrics
- **Logging optimization**: Extracted common logging patterns

## License

Open source project by Cani 

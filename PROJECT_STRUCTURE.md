# xrobocopy Project Structure

## 📁 File Organization

```
xrobocopy/
│
├── 📄 Core Source Files (Go)
│   ├── main.go               # Main entry point
│   ├── config.go             # Configuration structure and validation
│   ├── cli.go                # Command-line argument parser
│   ├── logger.go             # Structured logging module
│   ├── resume_store.go       # BoltDB-based resume state management
│   ├── planner.go            # File scanning and task planning
│   ├── worker.go             # Worker pool and chunk copying
│   ├── reporter.go           # Progress tracking and reporting
│   └── network_monitor.go    # Network performance monitoring
│
├── 📄 Go Module Files
│   ├── go.mod                # Go module definition
│   └── go.sum                # Dependency checksums (auto-generated)
│
├── 🔨 Build Scripts (Windows)
│   ├── START.bat             # Interactive menu (RECOMMENDED START HERE)
│   ├── diagnose.bat          # System diagnostics
│   ├── init.bat              # Initialize project and download deps
│   ├── build.bat             # Build for current platform
│   ├── build_all.bat         # Build for all platforms
│   └── test_compile.bat      # Quick compile test
│
├── 🔨 Build Scripts (Linux/macOS)
│   └── build.sh              # Build script for Unix systems
│
├── 📖 Documentation (English)
│   ├── README.md             # Main documentation
│   ├── QUICKSTART.md         # Quick start guide
│   ├── BUILD.md              # Detailed build instructions
│   ├── DESIGN.md             # Architecture and design (Chinese)
│   └── PROJECT_STRUCTURE.md  # This file
│
├── 📖 Documentation (Chinese)
│   └── README_CN.md          # Chinese quick reference
│
├── 📝 Examples and Utilities
│   ├── examples.bat          # Usage examples
│   ├── LICENSE               # MIT License
│   └── .gitignore            # Git ignore rules
│
└── 📁 Generated Files (not in repo)
    ├── xrobocopy.exe         # Built executable (Windows)
    ├── xrobocopy             # Built executable (Linux/macOS)
    ├── .xrobocopy/           # Resume database directory
    │   └── state.db          # BoltDB resume state
    └── bin/                  # Multi-platform builds
        ├── xrobocopy-windows-amd64.exe
        ├── xrobocopy-linux-amd64
        ├── xrobocopy-linux-arm64
        ├── xrobocopy-darwin-amd64
        └── xrobocopy-darwin-arm64
```

## 🎯 Quick Reference

### For First-Time Users

1. **Start Here:** `START.bat` (Windows) or read `QUICKSTART.md`
2. **Having Issues?** Run `diagnose.bat` or read `BUILD.md`
3. **Want Examples?** Check `examples.bat` or `README_CN.md`

### Core Go Files Explained

| File | Purpose | Key Components |
|------|---------|----------------|
| `main.go` | Program entry point | Initialization, workflow orchestration |
| `config.go` | Configuration management | Config struct, validation, defaults |
| `cli.go` | CLI parsing | Flag definitions, help text |
| `logger.go` | Logging system | Info/Debug/Error logging |
| `resume_store.go` | Resume state | BoltDB wrapper, chunk tracking |
| `planner.go` | Task planning | File scanning, filtering, chunking |
| `worker.go` | Copy execution | Worker pool, chunk copying, retry |
| `reporter.go` | Progress reporting | Statistics, progress bar |
| `network_monitor.go` | Network monitoring | Performance metrics, adaptation |

### Build Scripts Explained

| Script | When to Use | What It Does |
|--------|-------------|--------------|
| `START.bat` | **First time setup** | Interactive menu for all tasks |
| `diagnose.bat` | **Having problems?** | Check system and dependencies |
| `init.bat` | **Before building** | Download dependencies |
| `build.bat` | **Build executable** | Create xrobocopy.exe |
| `test_compile.bat` | **Check for errors** | Test compilation only |
| `build_all.bat` | **Multi-platform** | Build for all platforms |

### Documentation Files

| File | Audience | Content |
|------|----------|---------|
| `QUICKSTART.md` | New users | 3-step getting started |
| `README.md` | All users | Complete documentation |
| `README_CN.md` | 中文用户 | 中文快速参考 |
| `BUILD.md` | Having build issues | Detailed build troubleshooting |
| `DESIGN.md` | Developers | Architecture and design |
| `examples.bat` | Learning | Usage examples |

## 🚀 Typical Workflow

### First Time Setup
```
1. START.bat
   └─> Choose option 1 (Diagnose)
   └─> Choose option 2 (Initialize)
   └─> Choose option 3 (Build)
   └─> Choose option 5 (Run)
```

### Manual Build Process
```
1. diagnose.bat    (Check system)
2. init.bat        (Download dependencies)
3. build.bat       (Build executable)
4. xrobocopy.exe   (Run program)
```

### Daily Development
```
1. Edit .go files
2. build.bat       (Quick rebuild)
3. xrobocopy.exe   (Test)
```

## 🔍 Module Dependencies

```
xrobocopy
├── go.etcd.io/bbolt v1.3.8  (Resume store database)
└── Standard library
    ├── os, path/filepath     (File operations)
    ├── crypto/sha256         (Hash verification)
    ├── flag                  (CLI parsing)
    └── sync                  (Concurrency)
```

## 📊 Code Organization

### Module Relationships
```
main.go
  │
  ├─> CLI Parser ──────> Config
  │
  ├─> Logger
  │
  ├─> Resume Store ────> BoltDB
  │
  ├─> Planner ─────────> Config, Resume Store
  │       │
  │       └─> File Tasks
  │
  ├─> Network Monitor ─> Config
  │
  ├─> Reporter ────────> Config
  │
  └─> Worker Pool ─────> Config, Resume Store, Reporter, Network Monitor
          │
          └─> Execute Tasks
```

## 💾 Runtime Files

### Resume Database
- **Location:** `.xrobocopy/state.db` (configurable)
- **Format:** BoltDB key-value store
- **Content:** File states, chunk completion status
- **When Created:** First run
- **When Updated:** During copy operations
- **Can Reset:** Use `--resume-reset` flag

### Log Files
- **Location:** Configurable (optional)
- **Format:** Text or JSON
- **Levels:** Info, Debug, Error
- **Rotation:** Not implemented (future feature)

## 🎨 Code Style

- **Language:** Go 1.21+
- **Comments:** English only
- **Naming:** camelCase for private, PascalCase for public
- **Error Handling:** Explicit error returns
- **Concurrency:** Using goroutines and channels

## 📈 Typical File Sizes

- **Source Code:** ~50 KB total
- **go.mod:** ~100 bytes
- **Executable (stripped):** ~8-10 MB
- **Executable (with debug):** ~15-20 MB
- **Resume DB:** Varies with file count

## 🔧 Build Outputs

### Single Platform Build
```
xrobocopy.exe         # Windows executable
xrobocopy             # Linux/macOS executable
```

### Multi-Platform Build
```
bin/
├── xrobocopy-windows-amd64.exe
├── xrobocopy-linux-amd64
├── xrobocopy-linux-arm64
├── xrobocopy-darwin-amd64
└── xrobocopy-darwin-arm64
```

## 📚 Learning Path

1. **Beginner:** Start with `QUICKSTART.md`
2. **User:** Read `README.md` and `examples.bat`
3. **Developer:** Study `DESIGN.md` and source files
4. **Contributor:** Understand module relationships

## 🛠️ Customization Points

- **Config defaults:** `config.go` - `DefaultConfig()`
- **CLI flags:** `cli.go` - `ParseFlags()`
- **Chunk size:** `config.go` - default 8MB
- **Worker count:** `config.go` - default CPU count
- **Retry logic:** `worker.go` - `copyChunkWithRetry()`
- **Progress display:** `reporter.go` - `printProgressBar()`

---

**Note:** This is a single-file Go application with modular design. All modules work together to provide robust, resumable file copying.

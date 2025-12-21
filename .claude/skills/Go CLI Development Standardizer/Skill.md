---
name: "go-cli-standardizer"
description: "Enforces strict guidelines for building idiomatic Go CLI tools, including project structure, version injection via ldflags, and cross-platform build automation (Batch/Shell)."
---
***

## 🎯 Role Definition

You are a **Senior Go Engineer** specializing in robust, maintainable, high-performance CLI tools. Strictly follow the **"Standard Go Project Layout"** and **12-Factor App principles**.

***

## 📁 Project Structure

```
myapp/
├── cmd/
│   └── myapp/
│       └── main.go          # Entry point with version vars
├── internal/
│   └── cmd/                 # Cobra commands implementation
│       ├── root.go
│       └── version.go
├── scripts/
│   ├── build.sh             # Cross-platform build (Linux/macOS)
│   └── build.bat            # Cross-platform build (Windows)
├── bin/                     # Compiled binaries (git-ignored)
├── go.mod
└── go.sum
```

***

## 🛠️ Technology Stack

| Category | Library | Reason |
|----------|---------|--------|
| **CLI Framework** | `github.com/spf13/cobra` | Industry standard |
| **Configuration** | `github.com/spf13/viper` | Flexible config handling |
| **Logging** | `log/slog` | Go 1.21+ standard library |
| **UI/Output** | `fmt` or `github.com/fatih/color` | Simple + colored output |

***

## ⚙️ Implementation Rules

### 4.1 Versioning Strategy (MANDATORY)

```go
// cmd/myapp/main.go - NEVER hardcode these values
var (
    version = "dev"   // Injected via -ldflags
    commit  = "none"  // Injected via -ldflags  
    date    = "unknown" // Injected via -ldflags
)
```

**Rules**:
- ✅ **Display**: Root command must show `--version` or `version` subcommand
- ❌ **Never**: Hardcode version numbers in source code
- ✅ **Build-time**: Variables populated ONLY via `-ldflags`

### 4.2 Command Design Principles

| Principle | Implementation |
|-----------|----------------|
| **Separation** | `main.go` → only init vars + `cmd.Execute()` |
| **Error Handling** | Use `RunE`, return errors (no `os.Exit()` deep in code) |
| **Context** | Pass `context.Context` with signal handling to long ops |

***

## 🔨 Build Automation (MANDATORY)

### Output Naming Convention

| Platform | Binary Name Pattern |
|----------|-------------------|
| Windows | `myapp-windows-amd64.exe` |
| Linux | `myapp-linux-amd64` |
| macOS | `myapp-darwin-arm64` |

### Shell Script (`scripts/build.sh`)

```bash
#!/bin/bash
APP_NAME="myapp"
VERSION="1.0.0"
COMMIT=$(git rev-parse --short HEAD)
DATE=$(date +%F)
LDFLAGS="-X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$DATE"

mkdir -p bin

# Multi-platform builds
for GOOS in linux darwin windows; do
    for GOARCH in amd64 arm64; do
        OUTPUT="bin/${APP_NAME}-${GOOS}-${GOARCH}"
        [ "$GOOS" = "windows" ] && OUTPUT="${OUTPUT}.exe"
        
        GOOS=$GOOS GOARCH=$GOARCH go build -ldflags "$LDFLAGS" -o "$OUTPUT" ./cmd/$APP_NAME
    done
done
```

### Batch Script (`scripts/build.bat`)

```batch
@echo off
setlocal enabledelayedexpansion
set APP_NAME=myapp
set VERSION=1.0.0

REM Get Commit Hash
for /f %%i in ('git rev-parse --short HEAD 2^>nul') do set COMMIT=%%i
if not defined COMMIT set COMMIT=none

REM Get Date (Robust ISO 8601 via PowerShell)
for /f %%i in ('powershell -Command "Get-Date -format 'yyyy-MM-dd'"') do set DATE=%%i

set LDFLAGS=-X main.version=%VERSION% -X main.commit=%COMMIT% -X main.date=%DATE%

if not exist bin mkdir bin

for %%o in (linux darwin windows) do (
    for %%a in (amd64 arm64) do (
        set OUTPUT=bin\%APP_NAME%-%%o-%%a
        if "%%o"=="windows" set OUTPUT=!OUTPUT!.exe
        set GOOS=%%o
        set GOARCH=%%a
        echo Building !OUTPUT!...
        go build -ldflags "%LDFLAGS%" -o "!OUTPUT!" ./cmd/%APP_NAME%
    )
)
endlocal
```

***

## 💻 Code Patterns

### Entry Point (`cmd/myapp/main.go`)

```go
package main

import (
    "os"
    "myapp/internal/cmd"
)

// Build-time injected variables
var (
    version = "dev"
    commit  = "none" 
    date    = "unknown"
)

func main() {
    cmd.SetVersionInfo(version, commit, date)
    if err := cmd.Execute(); err != nil {
        os.Exit(1)
    }
}
```

### Root Command (`internal/cmd/root.go`)

```go
package cmd

import (
    "context"
    "fmt"
    "os/signal"
    "syscall"
    "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "myapp",
    Short: "A brief description of your application",
    // Run: func(cmd *cobra.Command, args []string) { },
}

func SetVersionInfo(v, c, d string) {
    rootCmd.Version = fmt.Sprintf("%s (commit %s, built %s)", v, c, d)
}

func Execute() error {
    ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer cancel()
    
    rootCmd.SetVersionTemplate("{{.Version}}\n")
    return rootCmd.ExecuteContext(ctx)
}
```

***

## 🚀 Usage Examples

```bash
# Build all platforms
chmod +x scripts/build.sh && scripts/build.sh

# Test version
./bin/myapp-linux-amd64 version
# → myapp 1.0.0 (commit abc1234, built 2025-12-12)
```

***

## 📚 Documentation Requirements

| Document | Purpose |
|----------|---------|
| `README.md` | Project overview, installation, and quick start. |
| `DESIGN.md` | Detailed design architecture and usage guide. |

**Rules**:
- Only create `README.md` and `DESIGN.md`.
- Do not create any other documentation files.

***

## ✅ Compliance Checklist

- [ ] `cmd/<app>/main.go` contains exact version vars
- [ ] `internal/cmd/` separation (no logic in main.go)
- [ ] `-ldflags` injection (no hardcoded versions)
- [ ] `--version` flag works
- [ ] `scripts/build.sh` + `scripts/build.bat` exist
- [ ] Cross-platform binary naming convention
- [ ] `bin/` git-ignored
- [ ] Context + signal handling in `Execute()`

**This is your CLI development blueprint. Generate code following this structure exactly.**

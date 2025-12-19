# 构建说明

由于Go CLI标准化重构,构建步骤有所变化。请按以下步骤操作:

## Windows构建步骤

### 步骤1: 更新依赖

首先需要更新Go模块依赖:

```cmd
scripts\fix-deps.bat
```

或者手动执行:

```cmd
go mod tidy
```

### 步骤2: 构建所有平台

```cmd
scripts\build.bat
```

这将生成以下二进制文件在 `bin\` 目录:
- xrobocopy-windows-amd64.exe
- xrobocopy-windows-arm64.exe
- xrobocopy-linux-amd64
- xrobocopy-linux-arm64
- xrobocopy-darwin-amd64
- xrobocopy-darwin-arm64

### 快速开发构建(仅当前平台)

```cmd
scripts\quick-build.bat
```

这将生成 `bin\xrobocopy.exe`

## Linux/macOS构建步骤

### 步骤1: 更新依赖

```bash
./scripts/fix-deps.sh
```

或者:

```bash
go mod tidy
```

### 步骤2: 构建所有平台

```bash
./scripts/build.sh
```

### 快速开发构建

```bash
./scripts/quick-build.sh
```

## 常见问题

### 问题1: "missing go.sum entry"

**解决方案:** 运行 `go mod tidy`
```cmd
go mod tidy
```

### 问题2: "found packages main and core"

**原因:** internal/core目录中有文件的package声明不正确

**解决方案:** 确保所有 `internal/core/*.go` 文件的第一行是:
```go
package core
```

### 问题3: 构建失败 "go: command not found"

**原因:** Go未安装或未在PATH中

**解决方案:**
1. 从 https://golang.org/dl/ 下载并安装Go
2. 确保 `go` 命令在PATH中

### 问题4: 权限错误(Linux/macOS)

**解决方案:**
```bash
chmod +x scripts/*.sh
```

## 验证构建

构建成功后,验证可执行文件:

```cmd
REM Windows
.\bin\xrobocopy-windows-amd64.exe version

REM Linux/macOS
./bin/xrobocopy-linux-amd64 version
```

应该看到类似输出:
```
xrobocopy version 1.3.4
  commit: 5b03318
  built:  2025-12-19
```

## 手动构建(高级)

如果自动脚本有问题,可以手动构建:

```cmd
REM 设置版本变量
set VERSION=1.3.4
set COMMIT=5b03318
set DATE=2025-12-19
set LDFLAGS=-X main.version=%VERSION% -X main.commit=%COMMIT% -X main.date=%DATE%

REM Windows 64位
set GOOS=windows
set GOARCH=amd64
go build -ldflags "%LDFLAGS%" -o bin\xrobocopy-windows-amd64.exe ./cmd/xrobocopy

REM Linux 64位
set GOOS=linux
set GOARCH=amd64
go build -ldflags "%LDFLAGS%" -o bin\xrobocopy-linux-amd64 ./cmd/xrobocopy
```

## 目录结构说明

```
xrobocopy/
├── cmd/xrobocopy/main.go    # 入口点(包含版本变量)
├── internal/
│   ├── cmd/                 # CLI命令层(Cobra)
│   └── core/                # 核心业务逻辑
├── scripts/                 # 构建脚本
│   ├── build.bat           # Windows全平台构建
│   ├── build.sh            # Linux/macOS全平台构建
│   ├── quick-build.bat     # Windows快速构建
│   ├── quick-build.sh      # Linux/macOS快速构建
│   ├── fix-deps.bat        # Windows依赖修复
│   └── fix-deps.sh         # Linux/macOS依赖修复
└── bin/                     # 构建输出
```

## 更多帮助

查看详细文档:
- `GO_CLI_MIGRATION.md` - 迁移指南
- `GO_CLI_IMPROVEMENTS_SUMMARY.md` - 改进总结
- `CLEANUP_REPORT.md` - 清理报告

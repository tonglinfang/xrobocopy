# Go CLI Development Standards Migration

本文档记录了xrobocopy项目向标准Go CLI开发规范的迁移过程。

## 迁移概述

本次重构遵循**Standard Go Project Layout**和**12-Factor App principles**,使项目结构更加清晰、可维护。

## 新项目结构

```
xrobocopy/
├── cmd/
│   └── xrobocopy/
│       └── main.go              # 入口点,仅包含版本变量和Execute调用
├── internal/
│   ├── cmd/                     # Cobra命令实现
│   │   ├── root.go             # 根命令和配置解析
│   │   └── version.go          # 版本命令
│   └── core/                    # 核心业务逻辑
│       ├── adaptive_scaler.go
│       ├── config.go
│       ├── logger.go
│       ├── planner.go
│       ├── reporter.go
│       ├── resume_store.go
│       ├── run.go              # 主执行函数
│       ├── worker.go
│       └── ...                 # 其他业务模块
├── scripts/
│   ├── build.sh                # Linux/macOS构建脚本
│   └── build.bat               # Windows构建脚本
├── bin/                        # 编译输出(git忽略)
├── go.mod
└── go.sum
```

## 主要改进

### 1. 版本管理策略 ✅

**之前:**
- 版本号硬编码在 `config.go`: `Version = "1.3.4"`

**现在:**
- 使用 `-ldflags` 在构建时注入版本信息
- `cmd/xrobocopy/main.go` 中定义变量:
  ```go
  var (
      version = "dev"     // 通过 -ldflags 注入
      commit  = "none"    // Git commit hash
      date    = "unknown" // 构建日期
  )
  ```

### 2. CLI框架集成 ✅

**新增依赖:**
- `github.com/spf13/cobra` - 命令行框架
- `github.com/spf13/viper` - 配置管理

**功能:**
- 标准化的命令结构
- 自动生成帮助信息
- 子命令支持 (`version`)
- 上下文传递和信号处理
- Robocopy兼容性支持 (`/MT`, `/L` 等)

### 3. 代码组织 ✅

**清晰的职责分离:**
- `cmd/xrobocopy/main.go` - 仅负责启动
- `internal/cmd/` - CLI层,处理命令和标志
- `internal/core/` - 业务逻辑,与CLI解耦

### 4. 跨平台构建 ✅

**构建脚本特性:**
- 自动获取Git commit hash
- 生成构建日期
- 支持多平台交叉编译:
  - Linux (amd64, arm64)
  - macOS (amd64, arm64)
  - Windows (amd64, arm64)
- 统一的二进制命名: `xrobocopy-{OS}-{ARCH}[.exe]`

## 使用方法

### 构建

**Linux/macOS:**
```bash
chmod +x scripts/build.sh
./scripts/build.sh
```

**Windows:**
```cmd
scripts\build.bat
```

### 运行

```bash
# 查看版本
./bin/xrobocopy-linux-amd64 version
# 输出: xrobocopy version 1.3.4
#         commit: abc1234
#         built:  2025-12-19

# 或使用 --version 标志
./bin/xrobocopy-linux-amd64 --version

# 运行复制操作
./bin/xrobocopy-linux-amd64 /source /dest --workers 8

# 查看帮助
./bin/xrobocopy-linux-amd64 --help
```

### 开发构建

```bash
# 快速构建当前平台
go build -o bin/xrobocopy ./cmd/xrobocopy

# 带版本信息构建
go build -ldflags "-X main.version=1.3.4 -X main.commit=$(git rev-parse --short HEAD) -X main.date=$(date +%Y-%m-%d)" -o bin/xrobocopy ./cmd/xrobocopy
```

## 向后兼容性

### Robocopy命令语法

新的CLI保持与原有Robocopy风格的兼容:

| 旧标志 | 新标志 | 说明 |
|-------|--------|------|
| `/MT:8` | `--mt 8` 或 `--workers 8` | 多线程数 |
| `/L` | `--l` 或 `--dry-run` | 仅列出,不复制 |

### 配置文件

所有原有的配置选项都通过命令行标志保留:
- `--adaptive` - 自适应模式
- `--resume-db` - 恢复状态数据库
- `--verify` - 验证模式
- `--bandwidth-limit` - 带宽限制
- 等等...

## 符合规范检查清单

- [x] `cmd/<app>/main.go` 包含版本变量
- [x] `internal/cmd/` 分离(main.go无业务逻辑)
- [x] `-ldflags` 注入(无硬编码版本)
- [x] `--version` 标志和 `version` 子命令
- [x] `scripts/build.sh` + `scripts/build.bat` 存在
- [x] 跨平台二进制命名规范
- [x] `bin/` 已git忽略
- [x] Context + 信号处理
- [x] Cobra + Viper 集成

## 迁移注意事项

### 包导入变化

旧代码:
```go
import "xrobocopy"  // 直接导入main包
```

新代码:
```go
import "xrobocopy/internal/core"  // 导入core包
```

### 原有文件

根目录的原有`.go`文件(除了`main.go`)仍然保留,但已被`internal/core/`中的文件替代。
建议在测试通过后删除这些旧文件。

## 技术栈

| 类别 | 库 | 版本 |
|------|-----|------|
| CLI框架 | github.com/spf13/cobra | v1.8.1 |
| 配置管理 | github.com/spf13/viper | v1.19.0 |
| 日志 | log/slog | 标准库 |
| 颜色输出 | github.com/fatih/color | v1.18.0 |
| 文件锁 | github.com/gofrs/flock | v0.13.0 |
| 嵌入式数据库 | go.etcd.io/bbolt | v1.3.8 |

## 下一步

1. **测试验证** - 运行现有测试套件确保功能正常
2. **性能测试** - 验证重构未影响性能
3. **清理旧文件** - 移除根目录的旧`.go`文件
4. **CI/CD集成** - 更新构建流程使用新脚本
5. **文档更新** - 更新README.md反映新结构

## 参考资料

- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
- [Cobra Documentation](https://cobra.dev/)
- [The Twelve-Factor App](https://12factor.net/)

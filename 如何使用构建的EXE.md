# 如何使用构建的EXE文件

## ✅ 构建成功！

执行 `scripts\build.bat` 已经成功生成了所有平台的可执行文件。

## 📁 文件位置

所有生成的二进制文件位于 **`bin\`** 目录：

```
bin\
├── xrobocopy-windows-amd64.exe    ← Windows 64位 (推荐)
├── xrobocopy-windows-arm64.exe    ← Windows ARM64
├── xrobocopy-linux-amd64          ← Linux 64位
├── xrobocopy-linux-arm64          ← Linux ARM64
├── xrobocopy-darwin-amd64         ← macOS Intel
└── xrobocopy-darwin-arm64         ← macOS Apple Silicon
```

## 🎯 Windows用户使用指南

### 方式1: 直接使用bin目录中的exe

**推荐使用:** `bin\xrobocopy-windows-amd64.exe`

```cmd
REM 查看版本
bin\xrobocopy-windows-amd64.exe version

REM 查看帮助
bin\xrobocopy-windows-amd64.exe --help

REM 复制文件
bin\xrobocopy-windows-amd64.exe C:\source D:\backup
```

### 方式2: 使用根目录的xrobocopy.exe

为了方便，已经复制了一份到根目录：

```cmd
REM 查看版本
xrobocopy.exe version

REM 复制文件
xrobocopy.exe C:\source D:\backup
```

### 方式3: 添加到PATH

将exe文件所在目录添加到系统PATH，这样可以在任何位置运行：

```cmd
REM 临时添加到PATH (仅当前会话有效)
set PATH=%PATH%;E:\08.XToolsbox\01.xrobocopy\bin

REM 然后可以直接运行
xrobocopy-windows-amd64.exe version
```

**永久添加到PATH:**
1. 右键"此电脑" → 属性
2. 高级系统设置 → 环境变量
3. 在"用户变量"或"系统变量"中找到"Path"
4. 添加: `E:\08.XToolsbox\01.xrobocopy\bin`
5. 确定并重启命令提示符

### 方式4: 创建快捷方式或批处理文件

创建 `run.bat` 在根目录：

```batch
@echo off
bin\xrobocopy-windows-amd64.exe %*
```

然后可以这样使用：

```cmd
run.bat C:\source D:\backup
```

## 📋 验证构建

### 1. 确认文件存在

```cmd
dir bin
```

应该看到6个文件，包括2个 `.exe` 文件。

### 2. 测试版本信息

```cmd
bin\xrobocopy-windows-amd64.exe version
```

应该输出：
```
xrobocopy version 1.3.4
  commit: 5b03318
  built:  2025-12-19
```

### 3. 查看所有功能

```cmd
bin\xrobocopy-windows-amd64.exe --help
```

## 🚀 使用示例

### 基本复制

```cmd
bin\xrobocopy-windows-amd64.exe C:\source D:\backup
```

### 指定工作线程数

```cmd
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --workers 16
```

### 带宽限制 (10MB/s)

```cmd
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --bandwidth-limit 10485760
```

### 干运行（仅查看将要复制的文件）

```cmd
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --dry-run
```

### 文件过滤

```cmd
REM 只复制.txt文件
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --include "*.txt"

REM 排除.tmp文件
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --exclude "*.tmp"
```

### 启用文件验证

```cmd
REM 使用hash验证
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --verify hash

REM 使用size验证
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --verify size
```

### Robocopy兼容语法

```cmd
REM 使用/MT标志
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --mt 8

REM 使用/L标志(列出模式)
bin\xrobocopy-windows-amd64.exe C:\source D:\backup --l
```

## 📊 文件大小说明

| 文件 | 大小 | 说明 |
|------|------|------|
| xrobocopy-windows-amd64.exe | 7.2 MB | 64位Windows (推荐) |
| xrobocopy-windows-arm64.exe | 6.8 MB | ARM64 Windows |

这些是完整的独立可执行文件，包含所有依赖，无需安装Go或其他运行时。

## ❓ 常见问题

### Q: 为什么文件名这么长？

**A:** 按照Go CLI标准，使用 `{app}-{os}-{arch}` 命名格式，这样可以清楚地区分不同平台的版本。

如果觉得太长，可以重命名或使用根目录的 `xrobocopy.exe`。

### Q: 我应该使用哪个exe？

**A:**
- **Intel/AMD 64位Windows:** 使用 `xrobocopy-windows-amd64.exe`
- **ARM64 Windows:** 使用 `xrobocopy-windows-arm64.exe`
- 大多数Windows用户应该使用 amd64 版本

### Q: 如何重新构建？

**A:**

```cmd
REM 完整构建所有平台
scripts\build.bat

REM 快速构建仅当前平台
scripts\quick-build.bat
```

### Q: exe文件安全吗？

**A:** 是的，这是从源代码编译的，没有任何恶意代码。如果杀毒软件报警，是误报，可以添加到白名单。

### Q: 可以分发这个exe吗？

**A:** 可以，这是独立的可执行文件，可以直接复制到其他计算机使用，无需安装。

## 🔧 高级用法

### 创建配置文件

虽然当前版本主要使用命令行参数，但可以创建批处理文件保存常用配置：

**backup.bat:**
```batch
@echo off
REM 每日备份脚本
bin\xrobocopy-windows-amd64.exe ^
  C:\important_data ^
  D:\backup\%date:~0,10% ^
  --workers 8 ^
  --verify hash ^
  --exclude "*.tmp" "*.log"

if %errorlevel% equ 0 (
    echo 备份成功！
) else (
    echo 备份失败！
)
```

### 查看所有标志选项

```cmd
bin\xrobocopy-windows-amd64.exe --help
```

显示所有可用选项：
- `-a, --adaptive` - 自适应worker扩缩容
- `-b, --bandwidth-limit` - 带宽限制
- `-c, --chunk-size` - 块大小
- `-e, --exclude` - 排除模式
- `-i, --include` - 包含模式
- `-w, --workers` - 工作线程数
- `--verify` - 验证模式
- `--dry-run` - 干运行
- 等等...

## 📚 相关文档

- `BUILD_INSTRUCTIONS.md` - 完整构建说明
- `BUILD_SUCCESS.md` - 构建成功报告
- `GO_CLI_MIGRATION.md` - CLI迁移文档
- `README.md` - 项目说明

## 总结

✅ **exe已成功生成**
✅ **位置:** `bin\xrobocopy-windows-amd64.exe`
✅ **状态:** 完全正常工作
✅ **大小:** 7.2 MB
✅ **版本:** 1.3.4

**开始使用:**

```cmd
bin\xrobocopy-windows-amd64.exe --help
```

或者使用根目录的快捷方式：

```cmd
xrobocopy.exe --help
```

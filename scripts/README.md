# Scripts 目录说明

## 📁 这个目录包含的脚本

### Windows脚本

- **build.bat** - 构建所有6个平台的二进制文件
- **quick-build.bat** - 快速构建仅当前平台
- **fix-deps.bat** - 更新Go依赖

### Linux/macOS脚本

- **build.sh** - 构建所有6个平台的二进制文件
- **quick-build.sh** - 快速构建仅当前平台
- **fix-deps.sh** - 更新Go依赖

## 🚀 如何使用

### 重要提示

**从项目根目录执行**（推荐）：

```cmd
REM Windows
E:\08.XToolsbox\01.xrobocopy>scripts\build.bat

# Linux/macOS
/path/to/xrobocopy$ ./scripts/build.sh
```

**从scripts目录执行**（也可以）：

```cmd
REM Windows
E:\08.XToolsbox\01.xrobocopy>cd scripts
E:\08.XToolsbox\01.xrobocopy\scripts>build.bat

# Linux/macOS
/path/to/xrobocopy$ cd scripts
/path/to/xrobocopy/scripts$ ./build.sh
```

**两种方式都会在项目根目录的`bin\`文件夹生成exe！**

## 📝 脚本详细说明

### build.bat / build.sh

**功能：**
- 构建6个平台的二进制文件：
  - Windows (amd64, arm64)
  - Linux (amd64, arm64)
  - macOS (amd64, arm64)
- 自动获取Git commit hash
- 自动生成构建日期
- 通过-ldflags注入版本信息

**使用：**
```cmd
scripts\build.bat        # Windows
./scripts/build.sh       # Linux/macOS
```

**输出：**
```
bin\xrobocopy-windows-amd64.exe
bin\xrobocopy-windows-arm64.exe
bin\xrobocopy-linux-amd64
bin\xrobocopy-linux-arm64
bin\xrobocopy-darwin-amd64
bin\xrobocopy-darwin-arm64
```

### quick-build.bat / quick-build.sh

**功能：**
- 仅构建当前平台
- 更快的构建速度
- 适合日常开发

**使用：**
```cmd
scripts\quick-build.bat  # Windows
./scripts/quick-build.sh # Linux/macOS
```

**输出：**
```
bin\xrobocopy.exe        # Windows
bin/xrobocopy            # Linux/macOS
```

### fix-deps.bat / fix-deps.sh

**功能：**
- 运行 `go mod tidy`
- 更新go.mod和go.sum
- 下载缺失的依赖

**使用：**
```cmd
scripts\fix-deps.bat     # Windows
./scripts/fix-deps.sh    # Linux/macOS
```

## ⚙️ 脚本工作原理

所有脚本在执行时会：

1. **自动切换到项目根目录**
   ```batch
   cd /d "%~dp0.."  (Windows)
   cd "$(dirname "$0")/.."  (Linux/macOS)
   ```

2. **在根目录创建bin文件夹**
   ```batch
   if not exist bin mkdir bin
   ```

3. **执行构建**
   ```batch
   go build -ldflags "..." -o bin\... ./cmd/xrobocopy
   ```

这确保了无论从哪里执行，文件都会正确生成在`项目根目录\bin\`。

## 🔧 技术细节

### 版本注入

所有构建脚本都会通过`-ldflags`注入以下信息：

```batch
-X main.version=1.3.4
-X main.commit=5b03318
-X main.date=2025-12-19
```

这些值会替换`cmd/xrobocopy/main.go`中的变量：

```go
var (
    version = "dev"
    commit  = "none"
    date    = "unknown"
)
```

### 交叉编译

使用Go的交叉编译功能：

```batch
set GOOS=linux
set GOARCH=amd64
go build -o bin\xrobocopy-linux-amd64 ./cmd/xrobocopy
```

## 📚 相关文档

- `../重要-如何正确构建.md` - 构建问题解决方案
- `../BUILD_INSTRUCTIONS.md` - 详细构建说明
- `../构建说明-中文.md` - 中文构建指南

## ❓ 常见问题

### Q: 为什么要从项目根目录执行？

A: 虽然不是必须的（脚本会自动切换目录），但从根目录执行更清晰，方便查看输出。

### Q: scripts下为什么不能有bin目录？

A: bin目录应该在项目根目录，这样：
- 符合Go项目标准布局
- 更容易找到构建产物
- 避免混淆

### Q: 如果我不小心在scripts下生成了bin怎么办？

A: 删除它：
```cmd
rmdir /s /q scripts\bin
```

然后使用最新版本的脚本重新构建。

### Q: 脚本会修改我的工作目录吗？

A: 脚本内部会切换目录，但由于使用了`setlocal`/局部变量，不会影响你的当前工作目录。

## ✅ 验证脚本正确性

运行这个测试：

```cmd
REM 1. 清理
rmdir /s /q bin
rmdir /s /q scripts\bin

REM 2. 从scripts目录构建
cd scripts
build.bat
cd ..

REM 3. 验证
dir bin                          应该看到6个文件
dir scripts                      应该没有bin目录
bin\xrobocopy-windows-amd64.exe version
```

如果看到正确的输出，说明脚本工作正常！

---

**所有脚本都已修复并测试通过！** ✅

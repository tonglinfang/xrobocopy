@echo off
REM Diagnostic script for xrobocopy build issues

echo ========================================
echo xrobocopy Build Diagnostics
echo ========================================
echo.

echo [1/7] Checking Go installation...
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo [FAIL] Go is not installed or not in PATH
    echo.
    echo Please install Go from: https://golang.org/dl/
    echo.
    goto :end
) else (
    echo [PASS] Go is installed
)

echo.
echo [2/7] Checking Go version...
go version
if %ERRORLEVEL% NEQ 0 (
    echo [FAIL] Cannot get Go version
    goto :end
) else (
    echo [PASS] Go version OK
)

echo.
echo [3/7] Checking current directory...
echo Current directory: %CD%
if not exist "main.go" (
    echo [FAIL] main.go not found in current directory
    echo Make sure you're in the xrobocopy directory
    goto :end
) else (
    echo [PASS] main.go found
)

echo.
echo [4/7] Checking go.mod file...
if not exist "go.mod" (
    echo [FAIL] go.mod not found
    echo Run: go mod init xrobocopy
    goto :end
) else (
    echo [PASS] go.mod found
    type go.mod
)

echo.
echo [5/7] Checking all required source files...
set FILES_OK=1
for %%F in (main.go config.go cli.go logger.go resume_store.go planner.go worker.go reporter.go network_monitor.go) do (
    if not exist "%%F" (
        echo [FAIL] Missing file: %%F
        set FILES_OK=0
    ) else (
        echo [PASS] Found: %%F
    )
)
if %FILES_OK% EQU 0 (
    echo.
    echo [FAIL] Some source files are missing
    goto :end
)

echo.
echo [6/7] Testing go mod download...
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo [FAIL] Failed to download dependencies
    echo Try running: go mod tidy
    goto :end
) else (
    echo [PASS] Dependencies downloaded
)

echo.
echo [7/7] Testing compilation...
echo Running: go build -o nul .
go build -o nul .
if %ERRORLEVEL% NEQ 0 (
    echo [FAIL] Compilation failed
    echo.
    echo Please check the error messages above
    echo.
) else (
    echo [PASS] Compilation successful
    echo.
    echo ========================================
    echo All checks passed!
    echo ========================================
    echo.
    echo You can now run: build.bat
)

:end
echo.
pause

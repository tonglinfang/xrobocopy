@echo off
setlocal enabledelayedexpansion

REM Change to project root directory (parent of scripts)
cd /d "%~dp0.."

REM ===== LOAD SIGNATURE CONFIGURATION =====
if not exist .buildinfo (
    echo ERROR: .buildinfo not found. Please create it with signature information.
    exit /b 1
)

REM Parse .buildinfo file (simple key=value format)
for /f "usebackq tokens=1,* delims==" %%a in (.buildinfo) do (
    set "line=%%a"
    REM Skip comments and empty lines
    if not "!line:~0,1!"=="#" if not "%%a"=="" (
        set "%%a=%%b"
    )
)

REM ===== DEPENDENCY CHECK =====
echo Checking dependencies...
go mod download >nul 2>&1
if errorlevel 1 (
    echo ERROR: Failed to download dependencies
    exit /b 1
)

go list -m all >nul 2>&1
if errorlevel 1 (
    echo ERROR: Dependency resolution failed
    echo HINT: Run 'scripts\fix_deps.bat' to update critical dependencies
    exit /b 1
)

REM ===== BUILD CONFIGURATION =====
REM Get Git commit hash (short)
for /f %%i in ('git rev-parse --short HEAD 2^>nul') do set COMMIT=%%i
if not defined COMMIT set COMMIT=none

REM Get build date in ISO 8601 format using PowerShell
for /f %%i in ('powershell -Command "Get-Date -Format 'yyyy-MM-dd'"') do set DATE=%%i

REM Build ldflags for version injection (including signature info)
set LDFLAGS=-X main.version=%VERSION% -X main.commit=%COMMIT% -X main.date=%DATE% -X main.author=%AUTHOR% -X main.license=%LICENSE% -X main.homepage=%HOMEPAGE%

echo Building %APP_NAME% v%VERSION% (commit: %COMMIT%, date: %DATE%)
echo ==================================================

REM Create bin directory if it doesn't exist
if not exist bin mkdir bin

REM Define platforms
set platforms=linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

REM Build for each platform
for %%p in (%platforms%) do (
    for /f "tokens=1,2 delims=/" %%a in ("%%p") do (
        set GOOS=%%a
        set GOARCH=%%b
        set OUTPUT=bin\%APP_NAME%-%%a-%%b

        if "%%a"=="windows" (
            set OUTPUT=!OUTPUT!.exe
        )

        echo Building for %%a/%%b...
        set CGO_ENABLED=0
        set GOOS=%%a
        set GOARCH=%%b
        go build -ldflags "%LDFLAGS%" -o "!OUTPUT!" ./cmd/%APP_NAME%

        if !errorlevel! equ 0 (
            echo   [32m√[0m !OUTPUT!
        ) else (
            echo   [31m×[0m Failed to build for %%a/%%b
            exit /b 1
        )
    )
)

echo ==================================================
echo Build completed successfully!
echo.
echo Binaries available in .\bin\
dir /b bin\

endlocal

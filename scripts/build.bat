@echo off
setlocal enabledelayedexpansion

REM Cross-platform build script with signature injection
REM Ensure we are in the project root
cd /d "%~dp0.."

REM ===== LOAD SIGNATURE CONFIGURATION =====
if not exist .buildinfo (
    echo [ERROR] .buildinfo not found. Please create it with signature information.
    exit /b 1
)

REM Parse .buildinfo file
for /f "usebackq tokens=1,* delims==" %%a in (.buildinfo) do (
    set "line=%%a"
    if not "!line:~0,1!"=="#" if not "%%a"=="" (
        set "%%a=%%b"
    )
)
echo [OK] Loaded configuration from .buildinfo

REM ===== DEPENDENCY CHECK =====
echo [INFO] Checking dependencies...
go mod download >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Failed to download dependencies
    exit /b 1
)

go list -m all >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Dependency resolution failed
    echo HINT: Run 'scripts\fix_deps.bat' to update critical dependencies
    exit /b 1
)

REM ===== BUILD CONFIGURATION =====
set COMMIT=none
for /f %%i in ('git rev-parse --short HEAD 2^>nul') do set COMMIT=%%i

set DATE=unknown
for /f %%i in ('powershell -Command "Get-Date -Format 'yyyy-MM-dd'"') do set DATE=%%i

set LDFLAGS=-X main.version=%VERSION% ^
            -X main.commit=%COMMIT% ^
            -X main.date=%DATE% ^
            -X main.author=%AUTHOR% ^
            -X main.license=%LICENSE%

if not defined BUILD_FLAGS set BUILD_FLAGS=-trimpath

echo [INFO] Building %APP_NAME% v%VERSION% (commit: %COMMIT%, date: %DATE%)
echo ==================================================

if not exist bin mkdir bin

REM ===== MULTI-PLATFORM BUILDS =====
set platforms=linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

for %%p in (%platforms%) do (
    for /f "tokens=1,2 delims=/" %%a in ("%%p") do (
        set GOOS=%%a
        set GOARCH=%%b
        set OUTPUT=bin\%APP_NAME%-%%a-%%b

        if "%%a"=="windows" set OUTPUT=!OUTPUT!.exe

        echo   - Building for %%a/%%b...
        set CGO_ENABLED=0
        set GOOS=%%a
        set GOARCH=%%b
        go build %BUILD_FLAGS% -ldflags "%LDFLAGS%" -o "!OUTPUT!" ./cmd/%APP_NAME%

        if !errorlevel! equ 0 (
            echo     [OK] !OUTPUT!
        ) else (
            echo     [ERROR] Failed to build for %%a/%%b
            exit /b 1
        )
    )
)

echo ==================================================
echo [OK] Build completed successfully!
echo.

echo Binaries available in .\bin\
dir /b bin\

endlocal

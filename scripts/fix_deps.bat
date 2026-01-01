@echo off
REM Updates critical dependencies for cross-platform builds
REM Run this script if you encounter build errors like "undefined: unix.CPUSet"

setlocal enabledelayedexpansion

REM Change to project root
cd /d "%~dp0.."

echo Updating critical system dependencies...
echo ========================================

REM Update system libraries (critical for cross-platform builds)
echo Updating golang.org/x/sys...
go get golang.org/x/sys@latest

echo Updating golang.org/x/net...
go get golang.org/x/net@latest

echo Updating golang.org/x/term...
go get golang.org/x/term@latest

REM Clean up and verify
echo Running go mod tidy...
go mod tidy

echo.
echo Verifying dependency resolution...
go list -m all >nul 2>&1
if errorlevel 1 (
    echo [31mX[0m Dependency verification failed
    echo Please check the error messages above
    exit /b 1
) else (
    echo [32m√[0m Dependencies updated successfully!
    echo.
    echo You can now run the build scripts:
    echo   scripts\build.bat
)

endlocal

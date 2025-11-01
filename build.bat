@echo off
REM Build script for xrobocopy (Windows)

echo ========================================
echo xrobocopy Build Script
echo ========================================
echo.

REM Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Go is not installed or not in PATH!
    echo Please install Go from https://golang.org/dl/
    echo.
    pause
    exit /b 1
)

echo Go version:
go version
echo.

echo Tidying go.mod and generating go.sum...
go mod tidy
if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Failed to tidy go.mod!
    echo.
    pause
    exit /b 1
)

echo.
echo Downloading dependencies...
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Failed to download dependencies!
    echo.
    pause
    exit /b 1
)

echo.
echo Building xrobocopy for Windows...
go build -o xrobocopy.exe -ldflags="-s -w" .

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ========================================
    echo Build successful: xrobocopy.exe
    echo ========================================
    echo.
    echo File info:
    dir xrobocopy.exe | findstr xrobocopy.exe
    echo.
    echo You can now run: xrobocopy.exe --help
) else (
    echo.
    echo ========================================
    echo Build failed! See errors above.
    echo ========================================
    echo.
    pause
    exit /b 1
)

echo.
echo Done!
pause

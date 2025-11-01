@echo off
REM Quick fix for missing go.sum or dependency issues

echo ========================================
echo Fixing Go Dependencies
echo ========================================
echo.

echo [1/3] Cleaning Go cache...
go clean -modcache
echo Done.

echo.
echo [2/3] Tidying go.mod and generating go.sum...
go mod tidy
if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Failed to tidy go.mod!
    pause
    exit /b 1
)
echo Done.

echo.
echo [3/3] Downloading dependencies...
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Failed to download dependencies!
    pause
    exit /b 1
)
echo Done.

echo.
echo ========================================
echo Dependencies fixed successfully!
echo ========================================
echo.
echo You can now run: build.bat
echo.
pause

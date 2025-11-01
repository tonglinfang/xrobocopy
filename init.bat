@echo off
REM Initialize Go module and download dependencies

echo ========================================
echo Initializing xrobocopy project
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

echo Tidying go.mod...
go mod tidy

if %ERRORLEVEL% NEQ 0 (
    echo ERROR: go mod tidy failed!
    pause
    exit /b 1
)

echo.
echo Downloading dependencies...
go mod download

if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Failed to download dependencies!
    pause
    exit /b 1
)

echo.
echo Verifying dependencies...
go mod verify

echo.
echo ========================================
echo Initialization complete!
echo ========================================
echo.
echo You can now run: build.bat
echo.
pause

@echo off
REM Quick compile test to check for errors

echo Checking for Go installation...
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo ERROR: Go is not installed or not in PATH!
    pause
    exit /b 1
)

echo.
echo Go version:
go version

echo.
echo Downloading dependencies...
go mod download

echo.
echo Running go vet (static analysis)...
go vet .

echo.
echo Checking for compile errors (no output)...
go build -o nul .

if %ERRORLEVEL% EQU 0 (
    echo.
    echo SUCCESS: Code compiles without errors!
) else (
    echo.
    echo ERROR: Compilation failed! See errors above.
)

echo.
pause

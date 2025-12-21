@echo off
REM Quick development build for current platform only

setlocal

REM Change to project root directory (parent of scripts)
cd /d "%~dp0.."

set APP_NAME=xrobocopy
set VERSION=1.4.0

for /f %%i in ('git rev-parse --short HEAD 2^>nul') do set COMMIT=%%i
if not defined COMMIT set COMMIT=dev

for /f %%i in ('powershell -Command "Get-Date -Format 'yyyy-MM-dd'"') do set DATE=%%i

set LDFLAGS=-X main.version=%VERSION% -X main.commit=%COMMIT% -X main.date=%DATE%

echo Building %APP_NAME% (dev build)...
echo Version: %VERSION% ^| Commit: %COMMIT% ^| Date: %DATE%

if not exist bin mkdir bin

REM Build for current platform
go build -ldflags "%LDFLAGS%" -o "bin\%APP_NAME%.exe" ./cmd/%APP_NAME%

echo [32m√[0m Build complete: bin\%APP_NAME%.exe
echo.
echo Test it:
echo   .\bin\%APP_NAME%.exe version
echo   .\bin\%APP_NAME%.exe --help

endlocal

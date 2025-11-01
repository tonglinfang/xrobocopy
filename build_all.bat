@echo off
REM Build script for xrobocopy - all platforms

echo Building xrobocopy for multiple platforms...

REM Windows AMD64
echo.
echo Building for Windows AMD64...
set GOOS=windows
set GOARCH=amd64
go build -o bin/xrobocopy-windows-amd64.exe -ldflags="-s -w" .

REM Linux AMD64
echo.
echo Building for Linux AMD64...
set GOOS=linux
set GOARCH=amd64
go build -o bin/xrobocopy-linux-amd64 -ldflags="-s -w" .

REM Linux ARM64
echo.
echo Building for Linux ARM64...
set GOOS=linux
set GOARCH=arm64
go build -o bin/xrobocopy-linux-arm64 -ldflags="-s -w" .

REM macOS AMD64
echo.
echo Building for macOS AMD64...
set GOOS=darwin
set GOARCH=amd64
go build -o bin/xrobocopy-darwin-amd64 -ldflags="-s -w" .

REM macOS ARM64 (Apple Silicon)
echo.
echo Building for macOS ARM64...
set GOOS=darwin
set GOARCH=arm64
go build -o bin/xrobocopy-darwin-arm64 -ldflags="-s -w" .

echo.
echo Build complete! Binaries are in the bin/ directory.
dir bin

echo.
echo Done!

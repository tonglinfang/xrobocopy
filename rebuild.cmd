@echo off
REM Quick rebuild script for xrobocopy
echo Building xrobocopy...

go build -ldflags "-X main.version=1.3.4 -X main.commit=5b03318 -X main.date=2025-12-19" -o bin\xrobocopy.exe .\cmd\xrobocopy

if %ERRORLEVEL% EQU 0 (
    echo.
    echo Build successful!
    echo.
    echo Testing executable:
    bin\xrobocopy.exe version
) else (
    echo.
    echo Build failed!
    exit /b 1
)

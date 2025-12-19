@echo off
echo Updating Go dependencies...
go mod tidy
if %errorlevel% equ 0 (
    echo [32mDependencies updated successfully![0m
) else (
    echo [31mFailed to update dependencies[0m
    exit /b 1
)

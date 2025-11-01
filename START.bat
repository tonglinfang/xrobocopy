@echo off
REM First-time setup and build script for xrobocopy

title xrobocopy - Setup and Build

:menu
cls
echo ========================================
echo     xrobocopy - Setup and Build
echo ========================================
echo.
echo Please choose an option:
echo.
echo 1. Run Diagnostics (Check if system is ready)
echo 2. Initialize Project (Download dependencies)
echo 3. Build xrobocopy (Create executable)
echo 4. Test Build (Quick compile test)
echo 5. Run xrobocopy (After building)
echo 6. View Help
echo 7. Exit
echo.
echo ----------------------------------------
echo Recommended for first time: Run 1, 2, then 3
echo ----------------------------------------
echo.
set /p choice="Enter your choice (1-7): "

if "%choice%"=="1" goto diagnose
if "%choice%"=="2" goto init
if "%choice%"=="3" goto build
if "%choice%"=="4" goto test
if "%choice%"=="5" goto run
if "%choice%"=="6" goto help
if "%choice%"=="7" goto exit

echo Invalid choice. Please try again.
pause
goto menu

:diagnose
cls
echo ========================================
echo Running Diagnostics...
echo ========================================
echo.
if exist "diagnose.bat" (
    call diagnose.bat
) else (
    echo ERROR: diagnose.bat not found!
    pause
)
goto menu

:init
cls
echo ========================================
echo Initializing Project...
echo ========================================
echo.
if exist "init.bat" (
    call init.bat
) else (
    echo ERROR: init.bat not found!
    pause
)
goto menu

:build
cls
echo ========================================
echo Building xrobocopy...
echo ========================================
echo.
if exist "build.bat" (
    call build.bat
) else (
    echo ERROR: build.bat not found!
    pause
)
goto menu

:test
cls
echo ========================================
echo Testing Compilation...
echo ========================================
echo.
if exist "test_compile.bat" (
    call test_compile.bat
) else (
    echo ERROR: test_compile.bat not found!
    pause
)
goto menu

:run
cls
if not exist "xrobocopy.exe" (
    echo ========================================
    echo ERROR: xrobocopy.exe not found!
    echo ========================================
    echo.
    echo Please build the project first (Option 3)
    echo.
    pause
    goto menu
)

echo ========================================
echo Running xrobocopy
echo ========================================
echo.
echo What would you like to do?
echo.
echo 1. Show version
echo 2. Show help
echo 3. Run with custom arguments
echo 4. Back to main menu
echo.
set /p runchoice="Enter your choice (1-4): "

if "%runchoice%"=="1" (
    xrobocopy.exe --version
    echo.
    pause
    goto run
)
if "%runchoice%"=="2" (
    xrobocopy.exe --help
    echo.
    pause
    goto run
)
if "%runchoice%"=="3" (
    echo.
    echo Enter your arguments (e.g., --source .\src --dest .\dst --dry-run):
    set /p args="Arguments: "
    xrobocopy.exe %args%
    echo.
    pause
    goto run
)
if "%runchoice%"=="4" goto menu

echo Invalid choice.
pause
goto run

:help
cls
echo ========================================
echo xrobocopy - Help and Documentation
echo ========================================
echo.
echo Available documentation:
echo.
echo 1. QUICKSTART.md - Quick start guide
echo 2. README.md - Full documentation
echo 3. BUILD.md - Detailed build instructions
echo 4. DESIGN.md - Architecture and design
echo 5. examples.bat - Usage examples
echo.
echo To view a file, open it in a text editor.
echo.
echo Quick tips:
echo - First time: Run options 1, 2, 3 in order
echo - Having issues? Run option 1 (Diagnostics)
echo - After building: Run option 5 to use xrobocopy
echo.
pause
goto menu

:exit
cls
echo Thank you for using xrobocopy!
echo.
echo For questions or issues, check:
echo - BUILD.md for build problems
echo - README.md for usage help
echo - Run diagnose.bat for system checks
echo.
pause
exit

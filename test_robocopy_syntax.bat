@echo off
REM Test Robocopy-style syntax

echo ========================================
echo Testing xrobocopy with Robocopy syntax
echo ========================================
echo.

echo Test 1: Show help
echo Command: xrobocopy /?
echo.
xrobocopy /?
echo.
pause

echo.
echo Test 2: Simple copy (dry run)
echo Command: xrobocopy E:\work\test E:\Temp\test /L
echo.
xrobocopy E:\work\test E:\Temp\test /L
echo.
pause

echo.
echo Test 3: Copy with subdirectories (dry run)
echo Command: xrobocopy E:\work\test E:\Temp\test /E /L
echo.
xrobocopy E:\work\test E:\Temp\test /E /L
echo.
pause

echo.
echo Test 4: Multi-threaded copy (dry run)
echo Command: xrobocopy E:\work\test E:\Temp\test /MT:4 /L
echo.
xrobocopy E:\work\test E:\Temp\test /MT:4 /L
echo.
pause

echo.
echo Test 5: Copy with exclusions (dry run)
echo Command: xrobocopy E:\work\test E:\Temp\test /E /XF *.tmp /L
echo.
xrobocopy E:\work\test E:\Temp\test /E /XF *.tmp /L
echo.
pause

echo.
echo Test 6: Restartable mode (dry run)
echo Command: xrobocopy E:\work\test E:\Temp\test /Z /R:5 /W:10 /L
echo.
xrobocopy E:\work\test E:\Temp\test /Z /R:5 /W:10 /L
echo.
pause

echo.
echo ========================================
echo All tests completed!
echo ========================================

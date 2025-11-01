@echo off
REM Test script to demonstrate improved progress display

echo ========================================
echo Testing Enhanced Progress Display
echo ========================================
echo.

REM Test 1: Copy with progress bar (default)
echo Test 1: Progress Bar Mode (Enhanced with ETA and Active Files)
echo --------------------------------------------------------
xrobocopy.exe . testdest /workers=2 /progress=bar /verify=size /loglevel=info

echo.
echo.
echo Test completed! The enhanced progress display shows:
echo  1. Multi-line progress bar with visual █ and ░ characters
echo  2. ETA (Estimated Time of Arrival)
echo  3. Elapsed time
echo  4. Active files being processed by each worker
echo  5. Real-time speed updates every 500ms
echo.

pause

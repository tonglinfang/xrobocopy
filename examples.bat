@echo off
REM Example usage of xrobocopy (Robocopy-compatible syntax)

echo ========================================
echo xrobocopy Usage Examples
echo (Robocopy-compatible syntax)
echo ========================================
echo.

echo 1. Basic copy
echo xrobocopy C:\src D:\dst
echo.

echo 2. Copy with subdirectories
echo xrobocopy C:\src D:\dst /E
echo.

echo 3. Copy with multi-threading (16 threads)
echo xrobocopy C:\src D:\dst /MT:16
echo.

echo 4. Copy only specific file types
echo xrobocopy C:\videos D:\backup *.mp4 *.mkv /E
echo.

echo 5. Copy excluding temporary files
echo xrobocopy C:\src D:\dst /E /XF *.tmp *.bak
echo.

echo 6. Copy excluding directories
echo xrobocopy C:\src D:\dst /E /XD temp cache node_modules
echo.

echo 7. Resume interrupted copy (restartable mode)
echo xrobocopy C:\large D:\backup /Z /R:5 /W:10
echo.

echo 8. Dry run to preview operations
echo xrobocopy C:\src D:\dst /L
echo.

echo 9. Copy with verbose logging
echo xrobocopy C:\src D:\dst /V
echo.

echo 10. Copy with log file
echo xrobocopy C:\src D:\dst /E /LOG:copy.log /TEE
echo.

echo 11. Copy with retry settings
echo xrobocopy C:\src D:\dst /Z /R:10 /W:30
echo.

echo 12. Network copy with restartable mode
echo xrobocopy \\server\share E:\local /Z /MT:8 /R:10 /W:60
echo.

echo 13. Copy excluding multiple file types and folders
echo xrobocopy C:\project D:\backup /E /XF *.tmp *.log /XD .git node_modules
echo.

echo 14. Copy with progress bar
echo xrobocopy C:\src D:\dst /E /ETA
echo.

echo 15. Copy without progress display
echo xrobocopy C:\src D:\dst /E /NP
echo.

echo ========================================
echo For more information, run: xrobocopy /?
echo ========================================

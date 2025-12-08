# CLI Output Color Highlighting

## Overview

xrobocopy now features comprehensive color highlighting for CLI output, making it easier to read and understand the copy operation progress and results.

## Features

### Colored Log Levels
- **INFO** - Cyan: General information messages
- **DEBUG** - Gray (dim): Detailed debug information
- **ERROR** - Red (bold): Error messages
- **WARN** - Yellow: Warning messages

### Progress Bar Colors
- **Filled portion** (█) - Green: Shows completed progress
- **Empty portion** (░) - Gray (dim): Shows remaining progress
- **Percentage** - Cyan: Current completion percentage
- **Speed/ETA** - Yellow: Transfer speed and estimated time
- **Worker count** - Cyan (bold): Number of active workers

### Status Colors
- **SUCCESS/COMPLETED** - Green: Successful operations
- **FAILED/ERROR** - Red: Failed operations
- **SKIPPED** - Yellow: Skipped files
- **PENDING/RESUME** - Blue: Waiting or resuming operations

### Summary Output
- **Section headers** - Cyan (bold): Summary section titles
- **File counts** - Cyan (bold): Total, completed, failed, skipped counts
- **Sizes** - Magenta: File and data sizes
- **Speeds** - Yellow: Transfer speeds
- **Durations** - White (bold): Operation durations
- **File paths** - White: File and directory paths

## Color Control

### Disabling Colors

Colors can be disabled in several ways:

1. **NO_COLOR environment variable**:
   ```bash
   NO_COLOR=1 xrobocopy source dest
   ```

2. **Output redirection** (automatic):
   ```bash
   xrobocopy source dest > output.log    # Colors disabled
   xrobocopy source dest 2>&1 | tee log  # Colors disabled
   ```

3. **Non-TTY output** (automatic):
   Colors are automatically disabled when output is not a terminal

### File Logging

When using file logging, the log files contain plain text without ANSI color codes, ensuring compatibility with log analysis tools.

## Example Output

```
[INFO]  2025/12/08 20:00:47 Starting xrobocopy v1.3.2
[INFO]  2025/12/08 20:00:47 Planning file copy operations...

[████████████████████] 45.9% 36.88/80.29GB 213MB/s W:16 ETA:3m28s

=== Copy Operation Summary ===
Duration: 5m 30s
Total files: 1000
Completed: 950
Failed: 10
Skipped: 40
Total size: 80.29 GB
Processed: 76.50 GB
Average speed: 232.50 MB/s
```

In a terminal, you would see:
- Blue/cyan [INFO] prefixes
- Green progress bar filled portion
- Cyan percentage (45.9%)
- Yellow speed (213MB/s) and ETA (3m28s)
- Cyan bold section headers
- Green "Completed: 950"
- Red "Failed: 10"
- Yellow "Skipped: 40"
- Magenta sizes
- Yellow speeds

## Color Theme

The default color theme uses carefully selected colors for optimal readability:

- **Primary accent**: Cyan - For headers and important info
- **Success**: Green - For completed operations
- **Error**: Red - For failures and errors
- **Warning**: Yellow - For skipped items and speeds
- **Highlight**: White bold - For durations and key values
- **Muted**: Gray - For secondary elements
- **Data**: Magenta - For sizes and measurements

The color scheme is designed to:
- Provide good contrast on both light and dark terminals
- Be accessible for common types of color blindness
- Draw attention to important information
- Make scanning output easier

## Technical Details

### Dependencies

The color support is provided by the `github.com/fatih/color` library, which:
- Automatically detects TTY capability
- Respects NO_COLOR environment variable
- Works on Windows, macOS, and Linux
- Provides thread-safe color operations
- Has minimal overhead

### Implementation

Colors are implemented through:
- `colors.go`: ColorTheme system with configurable color schemes
- `logger.go`: Colored log level prefixes
- `reporter.go`: Colored progress bars and summaries

All color operations are thread-safe and work correctly with concurrent output from multiple workers.

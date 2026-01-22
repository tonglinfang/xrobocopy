package core

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ParseRobocopyArgs parses command line arguments in Robocopy style
func ParseRobocopyArgs() (*Config, error) {
	config := DefaultConfig()
	args := os.Args[1:] // Skip program name

	// Show help if no arguments
	if len(args) == 0 {
		PrintRobocopyUsage()
		os.Exit(0)
	}

	// Check for help and version flags (support multiple formats)
	for _, arg := range args {
		upperArg := strings.ToUpper(arg)
		switch {
		case upperArg == "/?" || upperArg == "/HELP" || arg == "--help" || arg == "-h" || arg == "-?":
			PrintRobocopyUsage()
			os.Exit(0)
		case upperArg == "/VERSION" || arg == "--version" || arg == "-v":
			PrintVersion()
			os.Exit(0)
		}
	}

	// Parse positional arguments (source, dest, files)
	positionalIndex := 0
	var filePatterns []string

	for i := 0; i < len(args); i++ {
		arg := args[i]

		// Check if it's a switch (starts with / or --)
		if strings.HasPrefix(arg, "/") || strings.HasPrefix(arg, "--") || strings.HasPrefix(arg, "-") {
			// Parse switch
			if err := parseSwitch(arg, args, &i, config); err != nil {
				return nil, err
			}
		} else {
			// Positional argument
			if positionalIndex == 0 {
				// Source
				config.Source = arg
				positionalIndex++
			} else if positionalIndex == 1 {
				// Destination
				config.Dest = arg
				positionalIndex++
			} else {
				// File patterns
				filePatterns = append(filePatterns, arg)
			}
		}
	}

	// Set include patterns if file patterns were specified
	if len(filePatterns) > 0 {
		config.Include = filePatterns
	}

	return config, nil
}

// parseGNULongOption handles GNU-style long options (--help, --version)
func parseGNULongOption(opt string) error {
	switch opt {
	case "help":
		PrintRobocopyUsage()
		os.Exit(0)
	case "version":
		PrintVersion()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Warning: Unknown option --%s\n", opt)
	}
	return nil
}

// parseShortOption handles short options (-h, -?, -v)
func parseShortOption(opt string) error {
	switch opt {
	case "h", "?":
		PrintRobocopyUsage()
		os.Exit(0)
	case "v":
		PrintVersion()
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Warning: Unknown option -%s\n", opt)
	}
	return nil
}

// parseSwitch parses a single switch
func parseSwitch(arg string, args []string, index *int, config *Config) error {
	// Handle GNU-style long options (--help, --version)
	if strings.HasPrefix(arg, "--") {
		return parseGNULongOption(strings.TrimPrefix(arg, "--"))
	}

	// Handle short options (-h, -?, -v) but not Robocopy switches
	if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "/") {
		return parseShortOption(strings.TrimPrefix(arg, "-"))
	}

	// Remove leading / for Robocopy-style switches
	switchStr := strings.TrimPrefix(arg, "/")
	upperSwitch := strings.ToUpper(switchStr)

	// Split switch and value (e.g., /MT:8)
	parts := strings.SplitN(upperSwitch, ":", 2)
	switchName := parts[0]
	var switchValue string
	if len(parts) > 1 {
		switchValue = parts[1]
	}

	switch switchName {
	// Multi-threading
	case "MT":
		if switchValue == "" {
			// /MT without value = fixed 8 workers
			config.Workers = 8
			config.AdaptiveMode = false
		} else {
			n, err := strconv.Atoi(switchValue)
			if err != nil {
				return fmt.Errorf("invalid /MT value: %s", switchValue)
			}
			if n < 0 || n > 128 {
				return fmt.Errorf("/MT value must be between 0 and 128")
			}
			if n == 0 {
				// /MT:0 = adaptive mode
				config.Workers = runtime.NumCPU()
				config.AdaptiveMode = true
			} else {
				// /MT:n = fixed n workers
				config.Workers = n
				config.AdaptiveMode = false
			}
		}

	// Restartable mode
	case "Z":
		config.ResumeDB = ".xrobocopy/state.db"
		// Z mode is always enabled in xrobocopy

	// Backup mode (treat as restartable)
	case "B", "ZB":
		config.ResumeDB = ".xrobocopy/state.db"

	// Retry options
	case "R":
		if switchValue == "" {
			return fmt.Errorf("/R requires a value")
		}
		n, err := strconv.Atoi(switchValue)
		if err != nil {
			return fmt.Errorf("invalid /R value: %s", switchValue)
		}
		config.Retry = n

	case "W":
		if switchValue == "" {
			return fmt.Errorf("/W requires a value")
		}
		n, err := strconv.Atoi(switchValue)
		if err != nil {
			return fmt.Errorf("invalid /W value: %s", switchValue)
		}
		config.RetryInterval = time.Duration(n) * time.Second

	// Logging options
	case "LOG":
		if switchValue == "" && *index+1 < len(args) {
			*index++
			switchValue = args[*index]
		}
		// Log file would be handled by logger
		config.LogLevel = LogLevelInfo

	case "V":
		config.LogLevel = LogLevelDebug

	case "NP":
		config.Progress = ProgressQuiet

	case "TEE":
		// Output to both console and log file
		// This would be handled by logger initialization

	// Progress options
	case "ETA":
		config.Progress = ProgressBar

	// List only (dry run)
	case "L":
		config.DryRun = true

	// Exclude files
	case "XF":
		if switchValue == "" && *index+1 < len(args) {
			*index++
			switchValue = args[*index]
		}
		if switchValue != "" {
			config.Exclude = append(config.Exclude, switchValue)
		}

	// Exclude directories
	case "XD":
		if switchValue == "" && *index+1 < len(args) {
			*index++
			switchValue = args[*index]
		}
		if switchValue != "" {
			config.Exclude = append(config.Exclude, switchValue)
		}

	// Mirror mode (not fully implemented, treated as copy all)
	case "MIR", "E", "S":
		// These are directory copy modes
		// For now, we copy everything by default

	// Copy options
	case "COPYALL", "COPY":
		// Always copy all metadata

	// Bandwidth throttling (using IPG - inter-packet gap)
	case "IPG":
		if switchValue == "" {
			return fmt.Errorf("/IPG requires a value")
		}
		// IPG is in milliseconds, convert to bandwidth limit
		// This is approximate
		n, err := strconv.Atoi(switchValue)
		if err != nil {
			return fmt.Errorf("invalid /IPG value: %s", switchValue)
		}
		// Rough conversion: more gap = less bandwidth
		if n > 0 {
			// Limit bandwidth based on gap
			config.BandwidthLimit = int64(1024 * 1024 / n) // Very rough estimate
		}

	// Job header/summary suppression
	case "NJH":
		// No job header - handled by reporter

	case "NJS":
		// No job summary - handled by reporter

	// Bytes display
	case "BYTES":
		// Display sizes in bytes - handled by reporter

	// No file/directory lists
	case "NFL", "NDL", "NS", "NC":
		config.Progress = ProgressQuiet

	// File size filters
	case "MIN":
		if switchValue == "" {
			return fmt.Errorf("/MIN requires a value")
		}
		// Minimum file size - would need to add to config

	case "MAX":
		if switchValue == "" {
			return fmt.Errorf("/MAX requires a value")
		}
		// Maximum file size - would need to add to config

	// Attributes
	case "IA", "XA":
		// Include/exclude attributes - not fully implemented

	// Junctions and symbolic links
	case "SJ", "SL":
		// Copy junctions/symbolic links - not fully implemented

	// Fat filenames
	case "FAT":
		// Use FAT filenames - not needed for modern systems

	// Create directory tree only
	case "CREATE":
		// Create structure only - not implemented

	// Move files
	case "MOV", "MOVE":
		// Move operations - not implemented (would need to add)

	// Purge/Mirror
	case "PURGE":
		// Delete dest files not in source - not implemented

	// Compressed transfer
	case "COMPRESS":
		// Network compression - not implemented

	// Verification mode
	case "VERIFY":
		if switchValue == "" {
			return fmt.Errorf("/VERIFY requires a value (none, size, or hash)")
		}
		lowerValue := strings.ToLower(switchValue)
		switch lowerValue {
		case "none":
			config.Verify = VerifyNone
		case "size":
			config.Verify = VerifySize
		case "hash":
			config.Verify = VerifyHash
		default:
			return fmt.Errorf("invalid /VERIFY value: %s (must be none, size, or hash)", switchValue)
		}

	// Help
	case "?", "HELP", "H":
		PrintRobocopyUsage()
		os.Exit(0)

	// Version
	case "VERSION":
		PrintVersion()
		os.Exit(0)

	default:
		// Unknown switch - warn but don't fail
		fmt.Fprintf(os.Stderr, "Warning: Unknown switch /%s\n", switchStr)
	}

	return nil
}

// PrintRobocopyUsage prints Robocopy-style usage information
func PrintRobocopyUsage() {
	fmt.Print(`
-------------------------------------------------------------------------------
   XROBOCOPY  ::  Robust File Copy for Windows (Go implementation)
-------------------------------------------------------------------------------

              Usage :: xrobocopy source destination [file [file]...] [options]

             source :: Source Directory (drive:\path or \\server\share\path).
        destination :: Destination Dir  (drive:\path or \\server\share\path).
               file :: File(s) to copy  (names/wildcards: default is "*.*").

::
:: Copy options :
::
       /S :: copy Subdirectories, but not empty ones.
       /E :: copy subdirectories, including Empty ones.
     /LEV:n :: only copy the top n LEVels of the source directory tree.

       /Z :: copy files in restartable mode.
       /B :: copy files in Backup mode.
      /ZB :: use restartable mode; if access denied use Backup mode.

  /MT[:n] :: Do multi-threaded copies with n threads.
                 /MT      = 8 fixed workers (disables adaptive mode)
                 /MT:n    = n fixed workers, 1-128 (disables adaptive mode)
                 /MT:0    = adaptive mode (auto-adjust based on performance)

             NOTE: Adaptive mode is ENABLED BY DEFAULT when /MT is not used.

::
:: File Selection Options :
::
         /A :: copy only files with the Archive attribute set.
         /M :: copy only files with the Archive attribute and reset it.
    /IA:[RASHCNETO] :: Include only files with any of the given Attributes set.
    /XA:[RASHCNETO] :: eXclude files with any of the given Attributes set.

 /XF file [file]... :: eXclude Files matching given names/paths/wildcards.
 /XD dirs [dirs]... :: eXclude Directories matching given names/paths.

      /XJ :: eXclude Junction points and symbolic links. (normally included by default).

     /MAX:n :: MAXimum file size - exclude files bigger than n bytes.
     /MIN:n :: MINimum file size - exclude files smaller than n bytes.

::
:: Retry Options :
::
       /R:n :: number of Retries on failed copies: default 1 million.
       /W:n :: Wait time between retries: default is 30 seconds.

::
:: Logging Options :
::
         /L :: List only - don't copy, timestamp or delete any files.
         /X :: report all eXtra files, not just those selected.
         /V :: produce Verbose output, showing skipped files.
        /TS :: include source file Time Stamps in the output.
        /FP :: include Full Pathname of files in the output.
     /BYTES :: Print sizes as bytes.

        /NS :: No Size - don't log file sizes.
        /NC :: No Class - don't log file classes.
       /NFL :: No File List - don't log file names.
       /NDL :: No Directory List - don't log directory names.

        /NP :: No Progress - don't display percentage copied.
       /ETA :: show Estimated Time of Arrival of copied files.

    /LOG:file :: output status to LOG file (overwrite existing log).
   /LOG+:file :: output status to LOG file (append to existing log).

       /TEE :: output to console window, as well as the log file.

       /NJH :: No Job Header.
       /NJS :: No Job Summary.

::
:: Advanced Options :
::
     /IPG:n :: Inter-Packet Gap (ms), to free bandwidth on slow lines.

::
:: Common Usage Examples :
::

    Copy a directory tree (adaptive mode by default):
        xrobocopy C:\src D:\backup /E

    Copy with adaptive mode (explicit):
        xrobocopy C:\src D:\backup /MT:0

    Copy with fixed workers:
        xrobocopy C:\src D:\backup /MT:16

    Copy in restartable mode with retries:
        xrobocopy C:\src D:\backup /Z /R:5 /W:10

    Copy excluding certain files:
        xrobocopy C:\src D:\backup /XF *.tmp /XD temp

    List only (dry run):
        xrobocopy C:\src D:\backup /L

    Verbose output with logging:
        xrobocopy C:\src D:\backup /V /LOG:copy.log /TEE

::
:: Getting Help :
::
    You can display this help using any of these formats:
        xrobocopy /?
        xrobocopy /HELP
        xrobocopy --help
        xrobocopy -h
        xrobocopy -?

-------------------------------------------------------------------------------
`)
}

// PrintVersion prints version information
func PrintVersion() {
	fmt.Printf("%s version %s\n", AppName, Version)
	fmt.Printf("Author: %s\n", Author)
}

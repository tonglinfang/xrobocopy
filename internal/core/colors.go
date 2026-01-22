package core

import (
	"os"

	"github.com/fatih/color"
)

// ColorTheme provides consistent coloring throughout the application
type ColorTheme struct {
	enabled bool

	// Log level colors
	Info    *color.Color
	Debug   *color.Color
	Error   *color.Color
	Warn    *color.Color
	Success *color.Color

	// UI element colors
	Header      *color.Color
	Highlight   *color.Color
	Muted       *color.Color
	Progress    *color.Color
	ProgressBar *color.Color

	// Status colors
	StatusOK      *color.Color
	StatusFail    *color.Color
	StatusSkip    *color.Color
	StatusPending *color.Color

	// Data colors
	Size   *color.Color
	Speed  *color.Color
	Count  *color.Color
	Path   *color.Color
}

var DefaultTheme *ColorTheme

func init() {
	DefaultTheme = NewColorTheme()
}

// NewColorTheme creates a new color theme with sensible defaults
func NewColorTheme() *ColorTheme {
	// Check if colors should be disabled
	enabled := true
	if os.Getenv("NO_COLOR") != "" {
		enabled = false
	}

	theme := &ColorTheme{
		enabled: enabled,

		// Log levels
		Info:    color.New(color.FgCyan),
		Debug:   color.New(color.FgHiBlack),
		Error:   color.New(color.FgRed, color.Bold),
		Warn:    color.New(color.FgYellow),
		Success: color.New(color.FgGreen),

		// UI elements
		Header:      color.New(color.FgCyan, color.Bold),
		Highlight:   color.New(color.FgWhite, color.Bold),
		Muted:       color.New(color.FgHiBlack),
		Progress:    color.New(color.FgCyan),
		ProgressBar: color.New(color.FgGreen),

		// Status indicators
		StatusOK:      color.New(color.FgGreen),
		StatusFail:    color.New(color.FgRed),
		StatusSkip:    color.New(color.FgYellow),
		StatusPending: color.New(color.FgBlue),

		// Data display
		Size:  color.New(color.FgMagenta),
		Speed: color.New(color.FgYellow),
		Count: color.New(color.FgCyan, color.Bold),
		Path:  color.New(color.FgWhite),
	}

	// Disable colors if needed
	if !enabled {
		theme.disableAll()
	}

	return theme
}

// disableAll disables all colors in the theme
func (t *ColorTheme) disableAll() {
	t.Info.DisableColor()
	t.Debug.DisableColor()
	t.Error.DisableColor()
	t.Warn.DisableColor()
	t.Success.DisableColor()
	t.Header.DisableColor()
	t.Highlight.DisableColor()
	t.Muted.DisableColor()
	t.Progress.DisableColor()
	t.ProgressBar.DisableColor()
	t.StatusOK.DisableColor()
	t.StatusFail.DisableColor()
	t.StatusSkip.DisableColor()
	t.StatusPending.DisableColor()
	t.Size.DisableColor()
	t.Speed.DisableColor()
	t.Count.DisableColor()
	t.Path.DisableColor()
}

// Disable turns off colors for this theme
func (t *ColorTheme) Disable() {
	t.enabled = false
	t.disableAll()
}

// Enable turns on colors for this theme
func (t *ColorTheme) Enable() {
	t.enabled = true
	// Note: Individual color objects need to be recreated to re-enable
	*t = *NewColorTheme()
}

// IsEnabled returns whether colors are enabled
func (t *ColorTheme) IsEnabled() bool {
	return t.enabled
}

// FormatLogLevel returns a colored log level prefix
func (t *ColorTheme) FormatLogLevel(level string) string {
	colorMap := map[string]*color.Color{
		"INFO":  t.Info,
		"DEBUG": t.Debug,
		"ERROR": t.Error,
		"WARN":  t.Warn,
	}

	if c, ok := colorMap[level]; ok {
		suffix := " "
		if level == "DEBUG" || level == "ERROR" {
			suffix = ""
		}
		return c.Sprintf("[%s]%s", level, suffix)
	}
	return "[" + level + "] "
}

// FormatStatus returns a colored status indicator
func (t *ColorTheme) FormatStatus(status string) string {
	switch status {
	case "OK", "SUCCESS", "COMPLETED":
		return t.StatusOK.Sprint(status)
	case "FAILED", "ERROR":
		return t.StatusFail.Sprint(status)
	case "SKIPPED", "SKIP":
		return t.StatusSkip.Sprint(status)
	case "PENDING", "WAITING":
		return t.StatusPending.Sprint(status)
	default:
		return status
	}
}

// FormatHeader returns a colored header/section title
func (t *ColorTheme) FormatHeader(text string) string {
	return t.Header.Sprint(text)
}

// FormatPath returns a formatted file path
func (t *ColorTheme) FormatPath(path string) string {
	return t.Path.Sprint(path)
}

// FormatSize returns a colored size string
func (t *ColorTheme) FormatSize(size string) string {
	return t.Size.Sprint(size)
}

// FormatSpeed returns a colored speed string
func (t *ColorTheme) FormatSpeed(speed string) string {
	return t.Speed.Sprint(speed)
}

// FormatCount returns a colored count string
func (t *ColorTheme) FormatCount(count interface{}) string {
	return t.Count.Sprint(count)
}

// ColoredProgressBar returns a colored progress bar string
func (t *ColorTheme) ColoredProgressBar(filled, empty string) string {
	return t.ProgressBar.Sprint(filled) + t.Muted.Sprint(empty)
}

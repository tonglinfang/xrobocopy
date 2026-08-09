package core

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseSize(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
		wantErr  bool
	}{
		{"1B", 1, false},
		{"1KB", 1024, false},
		{"1MB", 1024 * 1024, false},
		{"1GB", 1024 * 1024 * 1024, false},
		{"8MB", 8 * 1024 * 1024, false},
		{"500", 500, false},  // Default to bytes
		{"", 0, true},        // Empty string
		{"invalid", 0, true}, // Non-numeric string
		{"65536garbage", 0, true},
		{"1.5MB", 0, true},
		{"9223372036854775807GB", 0, true},
		{"-1MB", -1048576, false}, // Negative values are parsed (validation happens elsewhere)
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseSize(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseSize() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.expected {
				t.Errorf("ParseSize() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{500, "500 B"},
		{1024, "1.00 KB"},
		{1024 * 1024, "1.00 MB"},
		{1536, "1.50 KB"},
		{8 * 1024 * 1024 * 1024, "8.00 GB"},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d", tt.input), func(t *testing.T) {
			got := FormatSize(tt.input)
			if got != tt.expected {
				t.Errorf("FormatSize() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	// Helper to create a valid base config
	validConfig := func() *Config {
		c := DefaultConfig()
		c.Source = "/src"
		c.Dest = "/dst"
		c.ResumeDB = "/tmp/custom.db" // Avoid auto-gen logic for simple validation
		return c
	}

	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{
			name:    "Valid Config",
			modify:  func(c *Config) {},
			wantErr: false,
		},
		{
			name: "Missing Source",
			modify: func(c *Config) {
				c.Source = ""
			},
			wantErr: true,
		},
		{
			name: "Missing Dest",
			modify: func(c *Config) {
				c.Dest = ""
			},
			wantErr: true,
		},
		{
			name: "Invalid Workers (Negative)",
			modify: func(c *Config) {
				c.Workers = -1
			},
			wantErr: true,
		},
		{
			name: "Workers Too High",
			modify: func(c *Config) {
				c.Workers = 2000
			},
			wantErr: true,
		},
		{
			name: "Invalid Chunk Size (Zero)",
			modify: func(c *Config) {
				c.ChunkSize = 0
			},
			wantErr: true,
		},
		{
			name: "Invalid Chunk Size (Too Small)",
			modify: func(c *Config) {
				c.ChunkSize = 1024 // 1KB < 64KB min
			},
			wantErr: true,
		},
		{
			name: "Invalid Chunk Size (Too Large)",
			modify: func(c *Config) {
				c.ChunkSize = 2 * 1024 * 1024 * 1024 // 2GB > 1GB max
			},
			wantErr: true,
		},
		{
			name: "Invalid Secure Channel",
			modify: func(c *Config) {
				c.SecureChannel = "invalid"
			},
			wantErr: true,
		},
		{
			name: "Invalid Verify Mode",
			modify: func(c *Config) {
				c.Verify = "magic"
			},
			wantErr: true,
		},
		{
			name: "Invalid Retry Interval",
			modify: func(c *Config) {
				c.RetryInterval = -1
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			// Need to mock file existence for Source check
			// Since Validate checks os.Stat(Source), we need a real path
			// Or we skip that check if we can't mock os.Stat easily.
			// Ideally, we create a temp dir for source.
			tmpDir := t.TempDir()
			cfg.Source = tmpDir

			tt.modify(cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()
	if c.Workers != 0 {
		t.Errorf("DefaultConfig().Workers = %d, want 0", c.Workers)
	}
	if !c.AdaptiveMode {
		t.Error("DefaultConfig().AdaptiveMode = false, want true")
	}
	if c.ChunkSize != 8*1024*1024 {
		t.Errorf("DefaultConfig().ChunkSize = %d, want 8MB", c.ChunkSize)
	}
}

func TestResumeDBGeneration(t *testing.T) {
	// This test verifies that providing default ResumeDB triggers generation logic
	c := DefaultConfig()
	tmpDir := t.TempDir()
	c.Source = tmpDir
	c.Dest = filepath.Join(tmpDir, "dst")

	// Default is ".xrobocopy/state.db"
	// Validate should change it to something containing "state-" and ".db"
	err := c.Validate()
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if c.ResumeDB == ".xrobocopy/state.db" {
		t.Error("ResumeDB was not updated from default")
	}
	if !strings.Contains(c.ResumeDB, "state-") {
		t.Errorf("ResumeDB %q does not contain 'state-'", c.ResumeDB)
	}
}

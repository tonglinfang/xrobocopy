package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/tonglinfang/scripttools/xrobocopy/internal/core"
)

func newWorkerTestCommand() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.Flags().Int("workers", 0, "")
	cmd.Flags().Int("mt", 0, "")
	cmd.Flags().Bool("adaptive", true, "")
	return cmd
}

func TestApplyWorkerConfigFixedWorkersDisableAdaptiveMode(t *testing.T) {
	cmd := newWorkerTestCommand()
	if err := cmd.Flags().Set("workers", "8"); err != nil {
		t.Fatal(err)
	}

	config := core.DefaultConfig()
	applyWorkerConfig(cmd, config)

	if config.Workers != 8 || config.AdaptiveMode {
		t.Fatalf("worker config = (%d, adaptive=%v), want (8, false)", config.Workers, config.AdaptiveMode)
	}
}

func TestApplyWorkerConfigExplicitAdaptiveModeIsPreserved(t *testing.T) {
	cmd := newWorkerTestCommand()
	if err := cmd.Flags().Set("workers", "8"); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Flags().Set("adaptive", "true"); err != nil {
		t.Fatal(err)
	}

	config := core.DefaultConfig()
	applyWorkerConfig(cmd, config)

	if config.Workers != 8 || !config.AdaptiveMode {
		t.Fatalf("worker config = (%d, adaptive=%v), want (8, true)", config.Workers, config.AdaptiveMode)
	}
}

func TestApplyWorkerConfigMTIsAlwaysFixed(t *testing.T) {
	cmd := newWorkerTestCommand()
	if err := cmd.Flags().Set("mt", "12"); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Flags().Set("adaptive", "true"); err != nil {
		t.Fatal(err)
	}

	config := core.DefaultConfig()
	applyWorkerConfig(cmd, config)

	if config.Workers != 12 || config.AdaptiveMode {
		t.Fatalf("worker config = (%d, adaptive=%v), want (12, false)", config.Workers, config.AdaptiveMode)
	}
}

func TestNormalizeRobocopyArgs(t *testing.T) {
	args := []string{"C:\\source", "D:\\dest", "/MT:12", "/L", "*.txt"}
	want := []string{"C:\\source", "D:\\dest", "--mt=12", "--l", "*.txt"}
	got := normalizeRobocopyArgs(args)

	if len(got) != len(want) {
		t.Fatalf("normalizeRobocopyArgs() length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("normalizeRobocopyArgs()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

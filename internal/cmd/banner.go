package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var bannerCmd = &cobra.Command{
	Use:   "banner",
	Short: "Display application signature and build information",
	Long:  `Display complete application signature including version, author, license, and build information.`,
	Run: func(cmd *cobra.Command, args []string) {
		printBanner()
	},
}

func init() {
	rootCmd.AddCommand(bannerCmd)
}

// printBanner displays the application signature in a modern minimalist style
func printBanner() {
	appName := strings.ToUpper(rootCmd.Use)
	// Extract just the command name (before first space)
	if idx := strings.Index(appName, " "); idx > 0 {
		appName = appName[:idx]
	}

	fmt.Printf("\n")
	fmt.Printf("  %s\n", appName)
	fmt.Printf("  %s\n\n", strings.Repeat("─", len(appName)))
	fmt.Printf("  Version     %s\n", GetVersion())
	fmt.Printf("  Commit      %s\n", GetCommit())
	fmt.Printf("  Built       %s\n", GetBuildDate())
	fmt.Printf("  Author      %s\n", GetAuthor())
	fmt.Printf("  License     %s\n", GetLicense())
	fmt.Printf("  Homepage    %s\n", GetHomepage())
	fmt.Printf("\n")
}

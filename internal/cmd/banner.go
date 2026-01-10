package cmd

import (
	"fmt"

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

// printBanner displays the application signature in the standard concise format
func printBanner() {
	fmt.Printf("%s v%s | Author: %s | License: %s\n", rootCmd.Name(), GetVersion(), GetAuthor(), GetLicense())
}

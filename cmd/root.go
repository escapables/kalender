package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version string

var rootCmd = &cobra.Command{
	Use:   "kalender",
	Short: "Portable offline CLI scheduler",
	Long: `Kalender is a portable offline CLI scheduler for Linux.

It calculates daily time allocation and generates schedules
based on tasks with deadlines and estimated hours.`,
	Run: func(cmd *cobra.Command, args []string) {
		// Default to status command
		statusCmd.Run(cmd, args)
	},
}

func Execute(v string) {
	version = v
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().Bool("no-color", false, "Disable colored output")
	rootCmd.Flags().BoolP("version", "v", false, "Print version")
}

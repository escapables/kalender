package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show today's plan",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Today: %s\n", time.Now().Format("Monday, January 2, 2006"))
		fmt.Println("\nNo tasks yet. Use 'kalender add' to create tasks.")
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

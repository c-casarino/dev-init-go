// Package cmd is storing all CLI commands
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "dev",
	Short: "Initializes directories for coding (laziness)",
	RunE: func(cmd *cobra.Command, args []string) error {
		_ = cmd.Help()
		os.Exit(1)
		return nil
	},

	SilenceErrors:              true,
	SilenceUsage:               true,
	SuggestionsMinimumDistance: 2,
	Version:                    "0.1.0",
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.SetVersionTemplate("dev version {{.Version}}\n")
}

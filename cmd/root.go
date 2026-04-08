package cmd

import (
	"fmt"
	"os"

	"github.com/mattt/asana-cli/internal"
	"github.com/spf13/cobra"
)

var outputFormat string
var jsonOutput bool

var rootCmd = &cobra.Command{
	Use:           "asana",
	Short:         "Command-line interface for Asana",
	Version:       internal.Version(),
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	return rootCmd.Execute()
}

func currentOutputFormat() string {
	return outputFormat
}

func init() {
	rootCmd.PersistentFlags().StringVar(&outputFormat, "output", "text", "Output format: text or json")
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Shortcut for --output json")
	rootCmd.PersistentPreRunE = func(_ *cobra.Command, _ []string) error {
		if jsonOutput {
			outputFormat = "json"
		}
		return validateOutputFormat(outputFormat)
	}

	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
}

func validateOutputFormat(format string) error {
	if format != "text" && format != "json" {
		return fmt.Errorf("invalid output format %q (expected text or json)", format)
	}
	return nil
}

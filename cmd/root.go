package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var outputFormat string

var rootCmd = &cobra.Command{
	Use:           "asana",
	Short:         "Command-line interface for Asana",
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
	rootCmd.PersistentPreRunE = func(_ *cobra.Command, _ []string) error {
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

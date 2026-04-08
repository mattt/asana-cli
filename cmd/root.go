package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/mattt/asana-cli/internal"
	"github.com/mattt/asana-cli/internal/asana"
	"github.com/spf13/cobra"
)

var outputFormat string
var jsonFieldsRaw string
var rootWeb bool

var rootCmd = &cobra.Command{
	Use:           "asana",
	Short:         "Command-line interface for Asana",
	Version:       internal.Version(),
	SilenceUsage:  true,
	SilenceErrors: true,
	Args:          cobra.MaximumNArgs(1),
	RunE:          runRoot,
}

func Execute() error {
	return rootCmd.Execute()
}

func currentOutputFormat() string {
	return outputFormat
}

func currentJSONFields() []string {
	fields := strings.TrimSpace(jsonFieldsRaw)
	if fields == "" || fields == "*" {
		return nil
	}
	parts := strings.Split(fields, ",")
	filtered := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			filtered = append(filtered, value)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return filtered
}

func init() {
	rootCmd.PersistentFlags().StringVar(&jsonFieldsRaw, "json", "", "Output JSON with comma-separated fields (use '*' for full payload)")
	rootCmd.Flags().BoolVarP(&rootWeb, "web", "w", false, "Open in browser when URL is passed directly")
	rootCmd.PersistentPreRunE = func(_ *cobra.Command, _ []string) error {
		if strings.TrimSpace(jsonFieldsRaw) != "" {
			outputFormat = "json"
			return nil
		}
		outputFormat = "text"
		return nil
	}

	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)
}

func runRoot(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}
	resourceType, gid, err := asana.ParseResourceFromURL(args[0])
	if err != nil {
		return fmt.Errorf("unknown command %q", args[0])
	}

	switch resourceType {
	case asana.ResourceTask:
		if rootWeb {
			return openTaskInBrowser(cmd, gid)
		}
		return runTasksViewByIdentifier(cmd, gid)
	case asana.ResourceProject:
		if rootWeb {
			return openProjectInBrowser(cmd, gid)
		}
		return runProjectsViewByIdentifier(cmd, gid)
	case asana.ResourceWorkspace:
		return runWorkspacesViewByIdentifier(cmd, gid)
	default:
		return errors.New("unsupported Asana URL resource")
	}
}

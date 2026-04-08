package cmd

import (
	"context"
	"errors"
	"strings"

	"github.com/mattt/asana-cli/internal/asana"
	"github.com/mattt/asana-cli/internal/output"
	"github.com/spf13/cobra"
)

var sectionsCmd = &cobra.Command{
	Use:   "sections",
	Short: "Manage sections",
}

var sectionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List sections in a project",
	RunE:  runSectionsList,
}

var (
	sectionsProject string
	sectionsLimit   int
	sectionsAll     bool
	sectionsFields  []string
)

func init() {
	rootCmd.AddCommand(sectionsCmd)
	sectionsCmd.AddCommand(sectionsListCmd)
	sectionsListCmd.Flags().StringVar(&sectionsProject, "project", "", "Project GID or URL")
	sectionsListCmd.Flags().IntVar(&sectionsLimit, "limit", 20, "Maximum sections to return")
	sectionsListCmd.Flags().BoolVar(&sectionsAll, "all", false, "Fetch all sections across pages")
	sectionsListCmd.Flags().StringSliceVar(&sectionsFields, "fields", []string{"gid", "name"}, "Section fields to fetch")
	_ = sectionsListCmd.MarkFlagRequired("project")
}

func runSectionsList(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	projectGID := resolveIdentifier(sectionsProject, asana.ResourceProject)
	if strings.TrimSpace(projectGID) == "" {
		return errors.New("--project is required")
	}
	sections, err := s.Client.ListSections(context.Background(), projectGID, sectionsFields, sectionsLimit, sectionsAll)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return writeJSON(cmd, sections)
	}
	for _, section := range sections {
		if err := output.WriteText(cmd.OutOrStdout(), "%s\t%s\n", section.GID, section.Name); err != nil {
			return err
		}
	}
	return nil
}

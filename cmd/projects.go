package cmd

import (
	"context"
	"fmt"

	"github.com/mattt/asana-cli/internal/output"
	"github.com/spf13/cobra"
)

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "Manage projects (defaults to list)",
	Args:  cobra.NoArgs,
	RunE:  runProjectsList,
}

var projectsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List projects in a workspace",
	RunE:  runProjectsList,
}

var projectsGetCmd = &cobra.Command{
	Use:   "get <project-gid>",
	Short: "Get project details",
	Aliases: []string{
		"view",
		"show",
	},
	Args: cobra.ExactArgs(1),
	RunE: runProjectsGet,
}

var (
	projectsWorkspace string
	projectsFields    []string
	projectGetFields  []string
)

func init() {
	rootCmd.AddCommand(projectsCmd)
	projectsCmd.AddCommand(projectsListCmd, projectsGetCmd)

	projectsListCmd.Flags().StringVar(&projectsWorkspace, "workspace", "", "Workspace GID or exact name")
	projectsListCmd.Flags().StringSliceVar(&projectsFields, "fields", []string{"gid", "name", "archived"}, "Project fields to fetch")

	projectsGetCmd.Flags().StringSliceVar(&projectGetFields, "fields", []string{"gid", "name", "archived"}, "Project fields to fetch")
}

func runProjectsList(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}

	selection, err := resolveWorkspaceSelection(context.Background(), s, projectsWorkspace, false)
	if err != nil {
		return err
	}

	projects, err := s.Client.ListProjects(context.Background(), selection.WorkspaceGID, projectsFields)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), projects)
	}
	if selection.Warning != "" {
		if err := output.WriteText(cmd.OutOrStdout(), "Note: %s\n", selection.Warning); err != nil {
			return err
		}
	}
	workspaceLabel := selection.WorkspaceGID
	if selection.WorkspaceName != "" {
		workspaceLabel = fmt.Sprintf("%s (%s)", selection.WorkspaceName, selection.WorkspaceGID)
	}
	if err := output.WriteText(cmd.OutOrStdout(), "Scope: workspace %s (%s)\n", workspaceLabel, selection.Source); err != nil {
		return err
	}
	if len(projects) == 0 {
		if selection.WorkspaceName != "" {
			return output.WriteText(cmd.OutOrStdout(), "No projects found in workspace %s.\n", selection.WorkspaceName)
		}
		return output.WriteText(cmd.OutOrStdout(), "No projects found in workspace %s.\n", selection.WorkspaceGID)
	}
	for _, project := range projects {
		if err := output.WriteText(cmd.OutOrStdout(), "%s\t%s\tarchived=%t\n", project.GID, project.Name, project.Archived); err != nil {
			return err
		}
	}
	return nil
}

func runProjectsGet(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}

	project, err := s.Client.GetProject(context.Background(), args[0], projectGetFields)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), project)
	}
	return output.WriteText(cmd.OutOrStdout(), "gid: %s\nname: %s\narchived: %t\n", project.GID, project.Name, project.Archived)
}

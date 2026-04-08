package cmd

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattt/asana-cli/internal/asana"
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
	projectsArchived  bool
	projectsLimit     int
	projectsSearch    string
	projectsFields    []string
	projectGetFields  []string
)

func init() {
	rootCmd.AddCommand(projectsCmd)
	projectsCmd.AddCommand(projectsListCmd, projectsGetCmd)

	projectsListCmd.Flags().StringVar(&projectsWorkspace, "workspace", "", "Workspace GID or exact name")
	projectsListCmd.Flags().BoolVar(&projectsArchived, "archived", false, "Include archived projects")
	projectsListCmd.Flags().IntVar(&projectsLimit, "limit", 20, "Maximum projects to return")
	projectsListCmd.Flags().StringVar(&projectsSearch, "search", "", "Case-insensitive project name filter")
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

	projects, err := s.Client.ListProjects(context.Background(), selection.WorkspaceGID, projectsFields, projectsLimit)
	if err != nil {
		return err
	}

	searchTerm := strings.TrimSpace(projectsSearch)
	if searchTerm != "" {
		filtered := make([]asana.Project, 0, len(projects))
		searchLower := strings.ToLower(searchTerm)
		for _, project := range projects {
			if strings.Contains(strings.ToLower(project.Name), searchLower) {
				filtered = append(filtered, project)
			}
		}
		projects = filtered
	}

	if !projectsArchived {
		filtered := make([]asana.Project, 0, len(projects))
		for _, project := range projects {
			if !project.Archived {
				filtered = append(filtered, project)
			}
		}
		projects = filtered
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), projects)
	}
	workspaceLabel := selection.WorkspaceGID
	if selection.WorkspaceName != "" {
		workspaceLabel = fmt.Sprintf("%s (%s)", selection.WorkspaceName, selection.WorkspaceGID)
	}
	archivedMode := "excluded"
	if projectsArchived {
		archivedMode = "included"
	}
	scopeSummary := fmt.Sprintf("workspace %s (%s, archived=%s, limit=%d)", workspaceLabel, selection.Source, archivedMode, projectsLimit)
	if searchTerm != "" {
		scopeSummary = fmt.Sprintf("%s, search=%q", scopeSummary, searchTerm)
	}
	emptyMessage := ""
	if len(projects) == 0 {
		if selection.WorkspaceName != "" {
			emptyMessage = fmt.Sprintf("No projects found in workspace %s.", selection.WorkspaceName)
		} else {
			emptyMessage = fmt.Sprintf("No projects found in workspace %s.", selection.WorkspaceGID)
		}
	}
	return writeProjectsListText(cmd.OutOrStdout(), selection.Warning, scopeSummary, projects, emptyMessage)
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
	return writeProjectDetailsText(cmd.OutOrStdout(), project)
}

func writeProjectsListText(w io.Writer, warning, scopeSummary string, projects []asana.Project, emptyMessage string) error {
	subtleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	scopeStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))
	activeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	archivedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))

	if warning != "" {
		if err := output.WriteText(w, "%s\n", subtleStyle.Render("Note: "+warning)); err != nil {
			return err
		}
	}
	if err := output.WriteText(w, "%s\n", scopeStyle.Render("Scope: "+scopeSummary)); err != nil {
		return err
	}
	if err := output.WriteText(w, "%s\n", subtleStyle.Render(fmt.Sprintf("Showing %d project(s)", len(projects)))); err != nil {
		return err
	}
	if len(projects) == 0 {
		return output.WriteText(w, "%s\n", subtleStyle.Render(emptyMessage))
	}

	const (
		gidWidth    = 16
		statusWidth = 10
		nameWidth   = 76
	)

	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		headerStyle.Width(gidWidth).Render("ID"),
		"  ",
		headerStyle.Width(statusWidth).Render("Status"),
		"  ",
		headerStyle.Width(nameWidth).Render("Name"),
	)

	lines := []string{header}
	for _, project := range projects {
		status := "active"
		statusRendered := activeStyle.Width(statusWidth).Render(status)
		if project.Archived {
			status = "archived"
			statusRendered = archivedStyle.Width(statusWidth).Render(status)
		}
		row := lipgloss.JoinHorizontal(
			lipgloss.Top,
			lipgloss.NewStyle().Width(gidWidth).Render(truncateRunes(project.GID, gidWidth)),
			"  ",
			statusRendered,
			"  ",
			lipgloss.NewStyle().Width(nameWidth).Render(truncateRunes(strings.TrimSpace(project.Name), nameWidth)),
		)
		lines = append(lines, row)
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("238")).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
	return output.WriteText(w, "%s\n", box)
}

func writeProjectDetailsText(w io.Writer, project asana.Project) error {
	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("241"))
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	valueStyle := lipgloss.NewStyle()

	status := "active"
	if project.Archived {
		status = "archived"
	}

	lines := []string{
		titleStyle.Render(project.Name),
		fmt.Sprintf("%s %s", labelStyle.Render("ID"), valueStyle.Render(project.GID)),
		fmt.Sprintf("%s %s", labelStyle.Render("Status"), valueStyle.Render(status)),
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("238")).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))

	return output.WriteText(w, "%s\n", box)
}

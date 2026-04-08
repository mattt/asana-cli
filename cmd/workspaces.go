package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mattt/asana-cli/internal/config"
	"github.com/mattt/asana-cli/internal/output"
	"github.com/spf13/cobra"
)

var workspacesCmd = &cobra.Command{
	Use:   "workspaces",
	Short: "Manage workspaces",
}

var workspacesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List accessible workspaces",
	RunE:  runWorkspacesList,
}

var workspacesGetCmd = &cobra.Command{
	Use:   "get <workspace-gid>",
	Short: "Get workspace details",
	Aliases: []string{
		"view",
		"show",
	},
	Args: cobra.ExactArgs(1),
	RunE: runWorkspacesGet,
}

var workspacesSetDefaultCmd = &cobra.Command{
	Use:   "set-default <workspace-gid-or-name>",
	Short: "Set default workspace in config",
	Args:  cobra.ExactArgs(1),
	RunE:  runWorkspacesSetDefault,
}

var workspaceGetFields []string

func init() {
	rootCmd.AddCommand(workspacesCmd)
	workspacesCmd.AddCommand(workspacesListCmd, workspacesGetCmd, workspacesSetDefaultCmd)
	workspacesGetCmd.Flags().StringSliceVar(
		&workspaceGetFields,
		"fields",
		[]string{"gid", "name", "is_organization"},
		"Workspace fields to fetch",
	)
}

func runWorkspacesList(cmd *cobra.Command, _ []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	workspaces, err := s.Client.ListWorkspaces(context.Background())
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), workspaces)
	}
	for _, workspace := range workspaces {
		if err := output.WriteText(cmd.OutOrStdout(), "%s\t%s\n", workspace.GID, workspace.Name); err != nil {
			return err
		}
	}
	return nil
}

func runWorkspacesGet(cmd *cobra.Command, args []string) error {
	s, err := loadSession()
	if err != nil {
		return err
	}
	workspace, err := s.Client.GetWorkspace(context.Background(), args[0], workspaceGetFields)
	if err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), workspace)
	}
	return output.WriteText(cmd.OutOrStdout(), "gid: %s\nname: %s\nis_organization: %t\n", workspace.GID, workspace.Name, workspace.IsOrganization)
}

func runWorkspacesSetDefault(cmd *cobra.Command, args []string) error {
	cfg, _, err := config.Load()
	if err != nil {
		return err
	}
	input := strings.TrimSpace(args[0])
	if input == "" {
		return errors.New("workspace gid cannot be empty")
	}

	defaultWorkspaceGID := input
	defaultWorkspaceName := ""
	s, sessionErr := loadSession()
	switch {
	case sessionErr == nil:
		gid, name, resolveErr := resolveWorkspaceByIdentifier(context.Background(), s.Client, input)
		if resolveErr != nil {
			if !looksLikeWorkspaceGID(input) {
				return resolveErr
			}
		} else {
			defaultWorkspaceGID = gid
			defaultWorkspaceName = name
		}
	case !looksLikeWorkspaceGID(input):
		return fmt.Errorf("workspace names require authentication; %w", sessionErr)
	}

	cfg.DefaultWorkspaceGID = defaultWorkspaceGID
	if _, err := config.Save(cfg); err != nil {
		return err
	}
	if currentOutputFormat() == "json" {
		result := map[string]any{
			"ok":                    true,
			"default_workspace_gid": cfg.DefaultWorkspaceGID,
		}
		if defaultWorkspaceName != "" {
			result["default_workspace_name"] = defaultWorkspaceName
		}
		return output.WriteJSON(cmd.OutOrStdout(), result)
	}
	if defaultWorkspaceName != "" {
		return output.WriteText(cmd.OutOrStdout(), "Set default workspace to %s (%s).\n", defaultWorkspaceName, cfg.DefaultWorkspaceGID)
	}
	return output.WriteText(cmd.OutOrStdout(), "Set default workspace to %s.\n", cfg.DefaultWorkspaceGID)
}

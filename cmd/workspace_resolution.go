package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/mattt/asana-cli/internal/asana"
	"golang.org/x/term"
)

type workspaceSelection struct {
	WorkspaceGID   string
	WorkspaceName  string
	UserTaskListID string
	Source         string
	Warning        string
}

func resolveWorkspaceSelection(ctx context.Context, s session, requested string, allowMyTasks bool) (workspaceSelection, error) {
	workspaces, err := s.Client.ListWorkspaces(ctx)
	if err != nil {
		return workspaceSelection{}, err
	}

	if strings.TrimSpace(requested) != "" {
		gid, name, err := workspaceIdentifierToGID(strings.TrimSpace(requested), workspaces)
		if err != nil {
			return workspaceSelection{}, err
		}
		return workspaceSelection{
			WorkspaceGID:  gid,
			WorkspaceName: name,
			Source:        "flag",
		}, nil
	}

	staleDefaultGID := ""
	if s.Config.DefaultWorkspaceGID != "" {
		if workspace, ok := findWorkspaceByGID(workspaces, s.Config.DefaultWorkspaceGID); ok {
			return workspaceSelection{
				WorkspaceGID:  workspace.GID,
				WorkspaceName: workspace.Name,
				Source:        "config",
			}, nil
		}
		staleDefaultGID = s.Config.DefaultWorkspaceGID
	}

	if len(workspaces) == 1 {
		return workspaceSelection{
			WorkspaceGID:  workspaces[0].GID,
			WorkspaceName: workspaces[0].Name,
			Source:        "single-workspace",
			Warning:       staleDefaultWarning(staleDefaultGID),
		}, nil
	}

	if allowMyTasks {
		taskList, err := s.Client.GetMyUserTaskList(ctx)
		if err != nil {
			if staleDefaultGID != "" {
				return workspaceSelection{}, fmt.Errorf("%s; failed to resolve My Tasks: %w", staleDefaultWarning(staleDefaultGID), err)
			}
			return workspaceSelection{}, fmt.Errorf("failed to resolve My Tasks: %w", err)
		}

		name := ""
		if workspace, ok := findWorkspaceByGID(workspaces, taskList.Workspace.GID); ok {
			name = workspace.Name
		}
		return workspaceSelection{
			WorkspaceGID:   taskList.Workspace.GID,
			WorkspaceName:  name,
			UserTaskListID: taskList.GID,
			Source:         "my-tasks",
			Warning:        staleDefaultWarning(staleDefaultGID),
		}, nil
	}

	if staleDefaultGID != "" {
		return workspaceSelection{}, fmt.Errorf("%s; pass --workspace <gid-or-name> or run `asana workspaces set-default <gid-or-name>`", staleDefaultWarning(staleDefaultGID))
	}
	return workspaceSelection{}, errors.New("could not resolve workspace; pass --workspace <gid-or-name> or run `asana workspaces set-default <gid-or-name>`")
}

func resolveWorkspaceByIdentifier(ctx context.Context, client *asana.Client, value string) (string, string, error) {
	workspaces, err := client.ListWorkspaces(ctx)
	if err != nil {
		return "", "", err
	}
	return workspaceIdentifierToGID(strings.TrimSpace(value), workspaces)
}

func workspaceIdentifierToGID(value string, workspaces []asana.Workspace) (string, string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", "", errors.New("workspace value cannot be empty")
	}

	for _, workspace := range workspaces {
		if workspace.GID == trimmed {
			return workspace.GID, workspace.Name, nil
		}
	}

	matches := make([]asana.Workspace, 0, 1)
	for _, workspace := range workspaces {
		if strings.EqualFold(workspace.Name, trimmed) {
			matches = append(matches, workspace)
		}
	}
	switch len(matches) {
	case 1:
		return matches[0].GID, matches[0].Name, nil
	case 0:
		return "", "", fmt.Errorf("workspace %q not found; run `asana workspaces list` to see valid values", trimmed)
	default:
		return "", "", fmt.Errorf("workspace name %q is ambiguous; use a workspace gid instead", trimmed)
	}
}

func findWorkspaceByGID(workspaces []asana.Workspace, gid string) (asana.Workspace, bool) {
	for _, workspace := range workspaces {
		if workspace.GID == gid {
			return workspace, true
		}
	}
	return asana.Workspace{}, false
}

func staleDefaultWarning(staleDefaultGID string) string {
	if staleDefaultGID == "" {
		return ""
	}
	return fmt.Sprintf("configured default workspace %q is no longer accessible", staleDefaultGID)
}

func looksLikeWorkspaceGID(value string) bool {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return false
	}
	_, err := strconv.ParseInt(trimmed, 10, 64)
	return err == nil
}

func canUseInteractivePrompt() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func promptForDefaultWorkspace(workspaces []asana.Workspace) (string, string, error) {
	options := make([]huh.Option[string], 0, len(workspaces)+1)
	options = append(options, huh.NewOption("Skip for now", ""))
	for _, workspace := range workspaces {
		label := workspace.Name
		if label == "" {
			label = workspace.GID
		} else {
			label = fmt.Sprintf("%s (%s)", workspace.Name, workspace.GID)
		}
		options = append(options, huh.NewOption(label, workspace.GID))
	}

	selected := ""
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Choose default workspace").
				Description("This will be used by commands when --workspace is omitted.").
				Options(options...).
				Value(&selected),
		),
	)
	if err := form.Run(); err != nil {
		return "", "", err
	}
	if selected == "" {
		return "", "", nil
	}
	if workspace, ok := findWorkspaceByGID(workspaces, selected); ok {
		return workspace.GID, workspace.Name, nil
	}
	return selected, "", nil
}

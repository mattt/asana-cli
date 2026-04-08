package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattt/asana-cli/internal/asana"
	"github.com/mattt/asana-cli/internal/config"
	"github.com/mattt/asana-cli/internal/output"
	"github.com/mattt/asana-cli/internal/secrets"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Store a personal access token in macOS Keychain",
	RunE:  runAuthLogin,
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status",
	RunE:  runAuthStatus,
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Delete stored personal access token",
	RunE:  runAuthLogout,
}

var (
	loginToken            string
	loginStdin            bool
	loginDefaultWorkspace string
)

func init() {
	rootCmd.AddCommand(authCmd)
	authCmd.AddCommand(authLoginCmd, authStatusCmd, authLogoutCmd)
	authLoginCmd.Flags().StringVar(&loginToken, "token", "", "Asana personal access token")
	authLoginCmd.Flags().BoolVar(&loginStdin, "stdin", false, "Read token from stdin")
	authLoginCmd.Flags().StringVar(&loginDefaultWorkspace, "default-workspace", "", "Default workspace GID or exact name for task listing/creation")
}

func runAuthLogin(cmd *cobra.Command, _ []string) error {
	token, err := readLoginToken(cmd.InOrStdin())
	if err != nil {
		return err
	}

	cfg, _, err := config.Load()
	if err != nil {
		return err
	}

	store := secrets.NewStore()
	account := cfg.KeychainAccount
	if account == "" {
		account = "default"
	}

	if err := store.SetToken(account, token); err != nil {
		return err
	}

	workspaceSource := ""
	workspaceName := ""
	workspaceNotice := ""
	client := asana.NewClient(token)

	if strings.TrimSpace(loginDefaultWorkspace) != "" {
		gid, name, err := resolveWorkspaceByIdentifier(context.Background(), client, strings.TrimSpace(loginDefaultWorkspace))
		if err != nil {
			return err
		}
		cfg.DefaultWorkspaceGID = gid
		workspaceName = name
		workspaceSource = "flag"
	} else {
		workspaces, listErr := client.ListWorkspaces(context.Background())
		if listErr != nil {
			workspaceNotice = fmt.Sprintf("Saved token, but could not fetch workspaces automatically: %v", listErr)
		} else {
			switch {
			case len(workspaces) == 1:
				cfg.DefaultWorkspaceGID = workspaces[0].GID
				workspaceName = workspaces[0].Name
				workspaceSource = "single-workspace"
			case len(workspaces) > 1 && canUseInteractivePrompt():
				selectedGID, selectedName, promptErr := promptForDefaultWorkspace(workspaces)
				if promptErr != nil {
					return promptErr
				}
				if selectedGID != "" {
					cfg.DefaultWorkspaceGID = selectedGID
					workspaceName = selectedName
					workspaceSource = "interactive-selection"
				}
			case len(workspaces) > 1:
				workspaceNotice = "Multiple workspaces detected; no default selected in non-interactive mode. Run `asana workspaces set-default <gid-or-name>`."
			}
		}
	}
	if _, err := config.Save(cfg); err != nil {
		return err
	}

	if currentOutputFormat() == "json" {
		result := map[string]any{
			"ok":                    true,
			"account":               account,
			"source":                "keychain",
			"default_workspace_gid": cfg.DefaultWorkspaceGID,
			"workspace_source":      workspaceSource,
		}
		if workspaceName != "" {
			result["default_workspace_name"] = workspaceName
		}
		if workspaceNotice != "" {
			result["notice"] = workspaceNotice
		}
		return output.WriteJSON(cmd.OutOrStdout(), result)
	}
	if err := output.WriteText(cmd.OutOrStdout(), "Saved token to Keychain account %q.\n", account); err != nil {
		return err
	}
	switch workspaceSource {
	case "flag":
		if workspaceName != "" {
			if err := output.WriteText(cmd.OutOrStdout(), "Set default workspace to %s (%s) from --default-workspace.\n", workspaceName, cfg.DefaultWorkspaceGID); err != nil {
				return err
			}
		} else if err := output.WriteText(cmd.OutOrStdout(), "Set default workspace to %s from --default-workspace.\n", cfg.DefaultWorkspaceGID); err != nil {
			return err
		}
	case "single-workspace":
		if workspaceName != "" {
			if err := output.WriteText(cmd.OutOrStdout(), "Auto-selected your only workspace: %s (%s).\n", workspaceName, cfg.DefaultWorkspaceGID); err != nil {
				return err
			}
		}
	case "interactive-selection":
		if workspaceName != "" {
			if err := output.WriteText(cmd.OutOrStdout(), "Selected default workspace: %s (%s).\n", workspaceName, cfg.DefaultWorkspaceGID); err != nil {
				return err
			}
		}
	}
	if workspaceNotice != "" {
		if err := output.WriteText(cmd.OutOrStdout(), "%s\n", workspaceNotice); err != nil {
			return err
		}
	}
	if cfg.DefaultWorkspaceGID != "" {
		return output.WriteText(cmd.OutOrStdout(), "Next: run `asana tasks list`.\n")
	}
	return output.WriteText(cmd.OutOrStdout(), "Next: run `asana workspaces list` then `asana workspaces set-default <gid-or-name>`.\n")
}

func runAuthStatus(cmd *cobra.Command, _ []string) error {
	cfg, _, err := config.Load()
	if err != nil {
		return err
	}
	account := cfg.KeychainAccount
	if account == "" {
		account = "default"
	}

	status := map[string]any{
		"authenticated":         false,
		"source":                "",
		"account":               account,
		"default_workspace_gid": cfg.DefaultWorkspaceGID,
		"effective_tasks_scope": "my-tasks",
	}
	if cfg.DefaultWorkspaceGID != "" {
		status["effective_tasks_scope"] = "workspace"
	}

	if os.Getenv("ASANA_PAT") != "" {
		status["authenticated"] = true
		status["source"] = "env"
	} else {
		_, err := secrets.NewStore().GetToken(account)
		switch {
		case err == nil:
			status["authenticated"] = true
			status["source"] = "keychain"
		case errors.Is(err, secrets.ErrNotFound):
			// Not authenticated.
		case errors.Is(err, secrets.ErrUnsupported):
			status["error"] = "keychain unsupported on this platform"
		default:
			return err
		}
	}

	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), status)
	}
	if status["authenticated"].(bool) {
		if err := output.WriteText(cmd.OutOrStdout(), "Authenticated via %s.\n", status["source"]); err != nil {
			return err
		}
		if cfg.DefaultWorkspaceGID != "" {
			return output.WriteText(cmd.OutOrStdout(), "Default workspace: %s\nTasks list scope: configured workspace\n", cfg.DefaultWorkspaceGID)
		}
		return output.WriteText(cmd.OutOrStdout(), "Default workspace: (not set)\nTasks list scope: My Tasks fallback\n")
	}
	if errMessage, ok := status["error"].(string); ok && errMessage != "" {
		return output.WriteText(cmd.OutOrStdout(), "Not authenticated (%s).\n", errMessage)
	}
	return output.WriteText(cmd.OutOrStdout(), "Not authenticated.\n")
}

func runAuthLogout(cmd *cobra.Command, _ []string) error {
	cfg, _, err := config.Load()
	if err != nil {
		return err
	}
	account := cfg.KeychainAccount
	if account == "" {
		account = "default"
	}

	err = secrets.NewStore().DeleteToken(account)
	if err != nil && !errors.Is(err, secrets.ErrNotFound) {
		return err
	}

	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), map[string]any{
			"ok":      true,
			"account": account,
		})
	}
	return output.WriteText(cmd.OutOrStdout(), "Removed stored token for account %q.\n", account)
}

func readLoginToken(stdin io.Reader) (string, error) {
	switch {
	case strings.TrimSpace(loginToken) != "":
		return strings.TrimSpace(loginToken), nil
	case loginStdin:
		data, err := io.ReadAll(stdin)
		if err != nil {
			return "", fmt.Errorf("read stdin token: %w", err)
		}
		token := strings.TrimSpace(string(data))
		if token == "" {
			return "", errors.New("stdin token is empty")
		}
		return token, nil
	case strings.TrimSpace(os.Getenv("ASANA_PAT")) != "":
		return strings.TrimSpace(os.Getenv("ASANA_PAT")), nil
	default:
		return "", errors.New("token is required (use --token, --stdin, or ASANA_PAT)")
	}
}

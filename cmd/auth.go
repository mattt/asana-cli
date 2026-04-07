package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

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
	loginToken string
	loginStdin bool
)

func init() {
	rootCmd.AddCommand(authCmd)
	authCmd.AddCommand(authLoginCmd, authStatusCmd, authLogoutCmd)
	authLoginCmd.Flags().StringVar(&loginToken, "token", "", "Asana personal access token")
	authLoginCmd.Flags().BoolVar(&loginStdin, "stdin", false, "Read token from stdin")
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
	if _, err := config.Save(cfg); err != nil {
		return err
	}

	if currentOutputFormat() == "json" {
		return output.WriteJSON(cmd.OutOrStdout(), map[string]any{
			"ok":      true,
			"account": account,
			"source":  "keychain",
		})
	}
	return output.WriteText(cmd.OutOrStdout(), "Saved token to Keychain account %q.\n", account)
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
		"authenticated": false,
		"source":        "",
		"account":       account,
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
		return output.WriteText(cmd.OutOrStdout(), "Authenticated via %s.\n", status["source"])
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

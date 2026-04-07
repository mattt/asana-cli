package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/mattt/asana-cli/internal/asana"
	"github.com/mattt/asana-cli/internal/config"
	"github.com/mattt/asana-cli/internal/secrets"
)

type session struct {
	Config config.Config
	Client *asana.Client
}

func loadSession() (session, error) {
	cfg, _, err := config.Load()
	if err != nil {
		return session{}, err
	}

	token, _, err := secrets.ResolveToken(cfg.KeychainAccount, secrets.NewStore())
	switch {
	case err == nil:
		return session{Config: cfg, Client: asana.NewClient(token)}, nil
	case errors.Is(err, secrets.ErrNotFound):
		return session{}, errors.New("not authenticated: run `asana auth login --token <pat>` or set ASANA_PAT")
	case errors.Is(err, secrets.ErrUnsupported):
		if os.Getenv("ASANA_PAT") != "" {
			return session{Config: cfg, Client: asana.NewClient(os.Getenv("ASANA_PAT"))}, nil
		}
		return session{}, errors.New("keychain is unavailable on this platform; set ASANA_PAT")
	default:
		return session{}, fmt.Errorf("load authentication token: %w", err)
	}
}

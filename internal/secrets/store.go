package secrets

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound    = errors.New("secret not found")
	ErrUnsupported = errors.New("secret storage unsupported on this platform")
)

type Store interface {
	SetToken(account, token string) error
	GetToken(account string) (string, error)
	DeleteToken(account string) error
}

func ResolveToken(account string, store Store) (token string, source string, err error) {
	if account == "" {
		account = "default"
	}
	if envToken := getenvToken(); envToken != "" {
		return envToken, "env", nil
	}

	token, err = store.GetToken(account)
	if err != nil {
		return "", "", fmt.Errorf("read token: %w", err)
	}
	return token, "keychain", nil
}

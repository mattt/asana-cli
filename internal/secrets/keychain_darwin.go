//go:build darwin

package secrets

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

const keychainService = "asana"

type KeychainStore struct{}

func NewStore() Store {
	return KeychainStore{}
}

func (KeychainStore) SetToken(account, token string) error {
	cmd := exec.Command(
		"security", "add-generic-password",
		"-a", account,
		"-s", keychainService,
		"-w", token,
		"-U",
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("security add-generic-password: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (KeychainStore) GetToken(account string) (string, error) {
	cmd := exec.Command(
		"security", "find-generic-password",
		"-a", account,
		"-s", keychainService,
		"-w",
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		errText := stderr.String()
		if strings.Contains(errText, "could not be found") {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("security find-generic-password: %w: %s", err, strings.TrimSpace(errText))
	}
	return strings.TrimSpace(string(output)), nil
}

func (KeychainStore) DeleteToken(account string) error {
	cmd := exec.Command(
		"security", "delete-generic-password",
		"-a", account,
		"-s", keychainService,
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		if strings.Contains(string(output), "could not be found") {
			return ErrNotFound
		}
		return fmt.Errorf("security delete-generic-password: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

package secrets

import (
	"errors"
	"testing"
)

type fakeStore struct {
	token string
	err   error
}

func (f fakeStore) SetToken(_, _ string) error {
	return nil
}

func (f fakeStore) GetToken(_ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.token, nil
}

func (f fakeStore) DeleteToken(_ string) error {
	return nil
}

func TestResolveTokenPrefersEnv(t *testing.T) {
	t.Setenv("ASANA_PAT", "env-token")
	token, source, err := ResolveToken("default", fakeStore{token: "keychain-token"})
	if err != nil {
		t.Fatalf("ResolveToken() error = %v", err)
	}
	if token != "env-token" {
		t.Fatalf("token = %q, want env-token", token)
	}
	if source != "env" {
		t.Fatalf("source = %q, want env", source)
	}
}

func TestResolveTokenFallsBackToStore(t *testing.T) {
	t.Setenv("ASANA_PAT", "")
	token, source, err := ResolveToken("default", fakeStore{token: "keychain-token"})
	if err != nil {
		t.Fatalf("ResolveToken() error = %v", err)
	}
	if token != "keychain-token" {
		t.Fatalf("token = %q, want keychain-token", token)
	}
	if source != "keychain" {
		t.Fatalf("source = %q, want keychain", source)
	}
}

func TestResolveTokenReturnsStoreError(t *testing.T) {
	t.Setenv("ASANA_PAT", "")
	_, _, err := ResolveToken("default", fakeStore{err: ErrNotFound})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
}

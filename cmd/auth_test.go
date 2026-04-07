package cmd

import (
	"strings"
	"testing"
)

func TestReadLoginTokenFromFlag(t *testing.T) {
	loginToken = " token-a "
	loginStdin = false
	t.Setenv("ASANA_PAT", "")

	token, err := readLoginToken(strings.NewReader(""))
	if err != nil {
		t.Fatalf("readLoginToken() error = %v", err)
	}
	if token != "token-a" {
		t.Fatalf("token = %q, want token-a", token)
	}
}

func TestReadLoginTokenFromStdin(t *testing.T) {
	loginToken = ""
	loginStdin = true
	t.Setenv("ASANA_PAT", "")

	token, err := readLoginToken(strings.NewReader(" token-b \n"))
	if err != nil {
		t.Fatalf("readLoginToken() error = %v", err)
	}
	if token != "token-b" {
		t.Fatalf("token = %q, want token-b", token)
	}
}

func TestReadLoginTokenRequiresInput(t *testing.T) {
	loginToken = ""
	loginStdin = false
	t.Setenv("ASANA_PAT", "")

	_, err := readLoginToken(strings.NewReader(""))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadConfigInXDGConfigHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	want := Config{
		DefaultWorkspaceGID: "123",
		KeychainAccount:     "account-a",
	}
	path, err := Save(want)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	cfg, loadedPath, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loadedPath != path {
		t.Fatalf("Load path = %q, want %q", loadedPath, path)
	}
	if cfg.DefaultWorkspaceGID != want.DefaultWorkspaceGID || cfg.KeychainAccount != want.KeychainAccount {
		t.Fatalf("loaded config = %#v, want %#v", cfg, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("config mode = %#o, want 0600", mode)
	}
}

func TestPathUsesXDGConfigHome(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", base)
	path, err := Path()
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}
	expected := filepath.Join(base, "asana", "config.toml")
	if path != expected {
		t.Fatalf("Path() = %q, want %q", path, expected)
	}
}

package config

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/salivare-io/gopriv/internal/model"
)

func TestLoadMissingConfig(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.toml")

	cfg, err := Load(ctx, path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(cfg, Config{}) {
		t.Fatalf("Load() = %v, want empty config", cfg)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.toml")

	orig := Config{
		Auth: AuthConfig{
			Method:     model.MethodSSH,
			SSHKeyPath: "/home/user/.ssh/id_ed25519",
		},
		CLI: CLIConfig{AutoSaveSSHKey: true},
		Hosts: []string{
			"github.com",
			"gitlab.com",
		},
	}

	if err := Save(ctx, path, orig); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(ctx, path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(loaded, orig) {
		t.Fatalf("Load() = %v, want %v", loaded, orig)
	}
}

func TestSaveCreatesDir(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "nested", "config.toml")

	cfg := Config{Auth: AuthConfig{Method: model.MethodHTTPS}}
	if err := Save(ctx, path, cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected config to exist: %v", err)
	}
}

func TestParseBoolCLI(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.toml")
	data := []byte("[cli]\nauto_save_ssh_key = true\n")

	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cfg, err := Load(ctx, path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.CLI.AutoSaveSSHKey {
		t.Fatalf("AutoSaveSSHKey = false, want true")
	}
}

package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/salivare-io/gopriv/internal/config"
	"github.com/salivare-io/gopriv/internal/logging"
	"github.com/salivare-io/gopriv/internal/model"
)

func TestResolveSettingsMissingSSHKey(t *testing.T) {
	app := New(logging.Setup(false))
	cfg := config.Config{}
	rc := model.RunOptions{UseSSH: true, SSHKey: "/no/such/key"}

	_, _, _, _, err := app.resolveSettings(
		context.Background(), rc, cfg, []string{"go", "get", "github.com/private/repo"},
	)
	if err == nil {
		t.Fatalf("expected error for missing ssh key")
	}
}

func TestResolveSettingsDefaultSSHKey(t *testing.T) {
	app := New(logging.Setup(false))
	tmp := t.TempDir()
	sshDir := filepath.Join(tmp, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	keyPath := filepath.Join(sshDir, "id_ed25519")
	if err := os.WriteFile(keyPath, []byte("dummy"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("HOME", tmp)

	cfg := config.Config{}
	rc := model.RunOptions{UseSSH: true}

	method, _, sshKeyPath, _, err := app.resolveSettings(
		context.Background(), rc, cfg, []string{"go", "get", "github.com/private/repo"},
	)
	if err != nil {
		t.Fatalf("resolveSettings() error = %v", err)
	}
	if method != model.MethodSSH {
		t.Fatalf("method = %q, want %q", method, model.MethodSSH)
	}
	if sshKeyPath != keyPath {
		t.Fatalf("ssh key path = %q, want %q", sshKeyPath, keyPath)
	}
}

func TestPersistConfigAutoSaveSSHKey(t *testing.T) {
	app := New(logging.Setup(false))
	ctx := context.Background()
	tmp := t.TempDir()

	keyPath := filepath.Join(tmp, "id_rsa")
	if err := os.WriteFile(keyPath, []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("HOME", tmp)

	cfgPath := filepath.Join(tmp, "config.toml")
	cfg := config.Config{CLI: config.CLIConfig{AutoSaveSSHKey: true}}
	rc := model.RunOptions{SSHKey: keyPath}

	storedPath, storedID, err := app.persistConfig(
		ctx, rc, cfgPath, cfg, model.MethodSSH, []string{"github.com"}, "", "",
	)
	if err != nil {
		t.Fatalf("maybeSaveConfig() error = %v", err)
	}
	if storedPath == "" {
		t.Fatalf("expected storedPath to be returned")
	}

	loaded, err := config.Load(ctx, cfgPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.Auth.SSHKeyPath == "" {
		t.Fatalf("expected ssh key path to be saved")
	}
	// Since we no longer copy keys, the saved path should equal the original keyPath.
	if loaded.Auth.SSHKeyPath != keyPath {
		t.Fatalf("config.Auth.SSHKeyPath = %q, want %q", loaded.Auth.SSHKeyPath, keyPath)
	}
	// The original file must still exist and have the expected permissions.
	if _, err := os.Stat(loaded.Auth.SSHKeyPath); err != nil {
		t.Fatalf("expected original ssh key to exist: %v", err)
	}
	if info, err := os.Stat(loaded.Auth.SSHKeyPath); err != nil {
		t.Fatalf("Stat() error = %v", err)
	} else if info.Mode().Perm() != 0o600 {
		t.Fatalf("ssh key mode = %v, want 0600", info.Mode().Perm())
	}

	// returned storedPath should match the path written into config
	if storedPath != loaded.Auth.SSHKeyPath {
		t.Fatalf("returned storedPath %q != config.Auth.SSHKeyPath %q", storedPath, loaded.Auth.SSHKeyPath)
	}
	_ = storedID // storedID is unused in this simplified flow
}

func TestPersistConfigNoAutoSave(t *testing.T) {
	app := New(logging.Setup(false))
	ctx := context.Background()
	tmp := t.TempDir()

	keyPath := filepath.Join(tmp, "id_rsa")
	if err := os.WriteFile(keyPath, []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("HOME", tmp)

	cfgPath := filepath.Join(tmp, "config.toml")
	cfg := config.Config{}
	rc := model.RunOptions{SSHKey: keyPath}

	// If AutoSaveSSHKey == false and the --save flag is not specified, config must not be written
	_, _, err := app.persistConfig(ctx, rc, cfgPath, cfg, model.MethodSSH, []string{"github.com"}, "", "")
	if err != nil {
		t.Fatalf("maybeSaveConfig() error = %v", err)
	}
	if _, err := os.Stat(cfgPath); err == nil {
		t.Fatalf("expected config not to be written")
	}
}

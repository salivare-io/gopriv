// Package config handles reading and writing gopriv configuration.
package config

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/salivare-io/gopriv/internal/model"
	"github.com/salivare-io/slogx"
)

// Config describes persisted settings for gopriv.
type Config struct {
	Auth  AuthConfig
	CLI   CLIConfig
	Hosts []string
}

// AuthConfig holds auth-related settings.
type AuthConfig struct {
	Method model.AuthMethod
	// SSHKeyPath points to the stored SSH private key file (original path).
	SSHKeyPath string
}

// CLIConfig holds gopriv CLI behavior settings.
type CLIConfig struct {
	// AutoSaveSSHKey controls whether gopriv should automatically persist
	// the provided --ssh-key path into the config (no file copy).
	AutoSaveSSHKey bool
}

// DefaultPath returns the default config path in the user home directory.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Clean(".gopriv/config.toml")
	}
	return filepath.Join(home, ".gopriv", "config.toml")
}

// Load reads and parses the config at path, returning an empty config if it does not exist.
func Load(ctx context.Context, path string) (Config, error) {
	const op = "config.Load"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.DebugContext(ctx, "config missing", "path", path)
			return Config{}, nil
		}
		log.ErrorContext(ctx, "read config failed", "path", path, slogx.Err(err))
		return Config{}, err
	}
	log.DebugContext(ctx, "config loaded", "path", path)
	return parseTOML(string(data))
}

// Save writes the config to path, creating parent directories as needed.
func Save(ctx context.Context, path string, cfg Config) error {
	const op = "config.Save"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.ErrorContext(ctx, "create config dir failed", "path", dir, slogx.Err(err))
		return err
	}
	contents := renderTOML(cfg)
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		log.ErrorContext(ctx, "write config failed", "path", path, slogx.Err(err))
		return err
	}
	log.InfoContext(ctx, "config saved", "path", path)
	return nil
}

func parseTOML(input string) (Config, error) {
	var cfg Config
	section := ""
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			section = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			continue
		}
		key, value, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		switch section {
		case "auth":
			if key == "method" {
				cfg.Auth.Method = model.AuthMethod(parseString(value))
			}
			if key == "ssh_key_path" {
				cfg.Auth.SSHKeyPath = parseString(value)
			}
		case "cli":
			if key == "auto_save_ssh_key" {
				if v, ok := parseBool(value); ok {
					cfg.CLI.AutoSaveSSHKey = v
				}
			}
		}
		if key == "hosts" {
			cfg.Hosts = parseStringArray(value)
		}
	}
	return cfg, nil
}

func parseString(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "\"")
	value = strings.TrimSuffix(value, "\"")
	return value
}

func parseStringArray(value string) []string {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "[") || !strings.HasSuffix(value, "]") {
		return nil
	}
	inner := strings.TrimSpace(value[1 : len(value)-1])
	if inner == "" {
		return nil
	}
	parts := strings.Split(inner, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		item = strings.TrimPrefix(item, "\"")
		item = strings.TrimSuffix(item, "\"")
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func parseBool(value string) (bool, bool) {
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

func renderTOML(cfg Config) string {
	var b strings.Builder
	if cfg.Auth.Method != "" || cfg.Auth.SSHKeyPath != "" {
		b.WriteString("[auth]\n")
		if cfg.Auth.Method != "" {
			b.WriteString(fmt.Sprintf("method = %q\n", string(cfg.Auth.Method)))
		}
		if cfg.Auth.SSHKeyPath != "" {
			b.WriteString(fmt.Sprintf("ssh_key_path = %q\n", cfg.Auth.SSHKeyPath))
		}
		b.WriteString("\n")
	}
	if cfg.CLI.AutoSaveSSHKey {
		b.WriteString("[cli]\n")
		b.WriteString("auto_save_ssh_key = true\n\n")
	}
	if len(cfg.Hosts) > 0 {
		b.WriteString("hosts = [")
		for i, host := range cfg.Hosts {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(fmt.Sprintf("%q", host))
		}
		b.WriteString("]\n")
	}
	return b.String()
}

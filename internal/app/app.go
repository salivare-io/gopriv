// Package app contains the core CLI workflow for gopriv.
//
// The App coordinates parsing gopriv flags, loading configuration,
// resolving authentication settings (SSH/HTTPS), persisting the SSH key
// path into the config (if requested), preparing environment variables
// and running the delegated `go` command.
package app

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/salivare-io/gopriv/internal/config"
	"github.com/salivare-io/gopriv/internal/host"
	"github.com/salivare-io/gopriv/internal/model"
	"github.com/salivare-io/gopriv/internal/runner"
	"github.com/salivare-io/slogx"
)

const toolName = "gopriv"

// App coordinates the CLI workflow.
type App struct {
	logger *slogx.Logger
}

// New creates a new App instance with the provided structured logger.
func New(logger *slogx.Logger) *App {
	return &App{logger: logger}
}

// Run executes the CLI flow for gopriv.
func (a *App) Run(args []string) error {
	const op = "app.Run"
	traceID := newTraceID()
	log := a.logger.With(
		slog.String("op", op),
		slog.String("trace_id", traceID),
	)
	ctx := slogx.ToContext(context.Background(), log)

	flagArgs, cmdArgs := splitArgs(args)
	cfg, cmdArgs, cfgPath, err := a.loadConfig(ctx, cmdArgs)
	if err != nil {
		return err
	}

	rc, err := a.parseFlags(ctx, flagArgs)
	if err != nil {
		return err
	}
	if rc.ShowCfg {
		if _, err := fmt.Fprintln(os.Stdout, cfgPath); err != nil {
			return err
		}
		return nil
	}
	if len(cmdArgs) == 0 {
		return errors.New("missing command; use -- to separate gopriv flags from the go command")
	}

	method, hosts, sshKeyPath, sshKeyID, err := a.resolveSettings(ctx, rc, cfg, cmdArgs)
	if err != nil {
		return err
	}

	sshKeyPath, sshKeyID, err = a.persistConfig(ctx, rc, cfgPath, cfg, method, hosts, sshKeyPath, sshKeyID)
	if err != nil {
		return err
	}

	if err := a.runCommand(ctx, cmdArgs, method, hosts, sshKeyPath, sshKeyID); err != nil {
		return err
	}

	log.Info("run completed")
	return nil
}

// splitArgs separates gopriv flags (everything before `--`) from the delegated
// command (everything after `--`). If `--` is not present, the entire args
// slice is returned as flagArgs and cmdArgs is empty.
func splitArgs(args []string) ([]string, []string) {
	for i, arg := range args {
		if arg == "--" {
			return args[:i], args[i+1:]
		}
	}
	return args, nil
}

func cwdOrDefault() string {
	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Clean(".")
	}
	return cwd
}

// parseFlags parses gopriv CLI flags from args and returns a populated
// model.RunOptions. This function only parses gopriv flags; the delegated
// go command must be provided after `--`.
func (a *App) parseFlags(ctx context.Context, args []string) (model.RunOptions, error) {
	const op = "app.parseFlags"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	fs := flag.NewFlagSet(toolName, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var rc model.RunOptions
	// keep original flag names for better UX, even if they are redundant in the presence of shorthands
	fs.BoolVar(&rc.UseSSH, model.FlagSSHLong, false, "use SSH instead of HTTPS for git fetch")
	fs.BoolVar(&rc.UseSSH, model.FlagSSHShort, false, "shorthand for --ssh")
	fs.BoolVar(&rc.UseHTTPS, model.FlagHTTPLong, false, "force HTTPS for git fetch")
	fs.BoolVar(&rc.UseHTTPS, model.FlagHTTPShort, false, "shorthand for --https")
	fs.BoolVar(&rc.Save, model.FlagSaveLong, false, "save detected hosts and auth method to config")
	fs.BoolVar(&rc.Save, model.FlagSaveShort, false, "shorthand for --save")
	fs.BoolVar(&rc.ShowCfg, model.FlagConfigLong, false, "print config path and exit")
	fs.BoolVar(&rc.ShowCfg, model.FlagConfigShort, false, "shorthand for --config")
	fs.StringVar(&rc.SSHKey, model.FlagSSHKeyLong, "", "path to SSH private key (forces SSH)")
	fs.StringVar(&rc.SSHKey, model.FlagSSHKeyShort, "", "shorthand for --ssh-key")
	// Debug
	fs.BoolVar(&rc.Debug, "debug", false, "enable debug logging")
	fs.BoolVar(&rc.Debug, "d", false, "shorthand for --debug")

	fs.Usage = func() {
		_, _ = fmt.Fprintf(fs.Output(), "Usage: %s [flags] -- <go command>\n\n", toolName)
		_, _ = fmt.Fprintln(fs.Output(), "Flags:")
		fs.PrintDefaults()
		_, _ = fmt.Fprintln(fs.Output(), "\nExamples:")
		_, _ = fmt.Fprintf(fs.Output(), "  %s --ssh -- go get github.com/private/repo\n", toolName)
		_, _ = fmt.Fprintf(fs.Output(), "  %s --ssh -- go install github.com/private/repo@latest\n", toolName)
		_, _ = fmt.Fprintf(fs.Output(), "  %s --save --ssh -- go get github.com/private/repo\n", toolName)
	}

	if err := fs.Parse(args); err != nil {
		log.ErrorContext(ctx, "flag parse failed", slogx.Err(err))
		return model.RunOptions{}, err
	}
	log.DebugContext(ctx, "flags parsed", "options", rc)
	return rc, nil
}

// loadConfig loads the configuration from the default path and returns the
// parsed config, the unchanged cmdArgs, and the path used.
func (a *App) loadConfig(ctx context.Context, cmdArgs []string) (config.Config, []string, string, error) {
	const op = "app.loadConfig"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	cfgPath := config.DefaultPath()
	cfg, err := config.Load(ctx, cfgPath)
	if err != nil {
		log.ErrorContext(ctx, "load config failed", "path", cfgPath, slogx.Err(err))
		return config.Config{}, cmdArgs, cfgPath, err
	}
	log.DebugContext(ctx, "config loaded", "path", cfgPath)
	return cfg, cmdArgs, cfgPath, nil
}

// resolveSettings determines the authentication method (SSH or HTTPS), the
// set of hosts to treat as private, and the SSH key path.
//
// It validates flag combinations and checks that any referenced key file exists.
// sshKeyID is returned empty (reserved for future use).
func (a *App) resolveSettings(ctx context.Context, rc model.RunOptions, cfg config.Config, cmdArgs []string) (model.AuthMethod, []string, string, string, error) {
	const op = "app.resolveSettings"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	method := cfg.Auth.Method
	if rc.UseSSH && rc.UseHTTPS {
		err := errors.New("choose only one of --ssh or --https")
		log.ErrorContext(ctx, "invalid flags", slogx.Err(err))
		return "", nil, "", "", err
	}
	if rc.SSHKey != "" {
		if rc.UseHTTPS {
			err := errors.New("ssh key provided with --https")
			log.ErrorContext(ctx, "invalid flags", slogx.Err(err))
			return "", nil, "", "", err
		}
		if !fileExists(rc.SSHKey) {
			err := fmt.Errorf("ssh key not found: %s", rc.SSHKey)
			log.ErrorContext(ctx, "ssh key missing", slogx.Err(err))
			return "", nil, "", "", err
		}
		rc.UseSSH = true
	}
	if rc.UseSSH {
		method = model.MethodSSH
	} else if rc.UseHTTPS {
		method = model.MethodHTTPS
	}

	hosts := host.ExtractHosts(ctx, cmdArgs)
	if len(hosts) == 0 {
		hosts = cfg.Hosts
	}

	// Resolve ssh key path: flag -> config -> default
	sshKeyPath := rc.SSHKey
	if sshKeyPath == "" && method != model.MethodHTTPS {
		sshKeyPath = cfg.Auth.SSHKeyPath
		if sshKeyPath != "" {
			method = model.MethodSSH
		}
	}
	if sshKeyPath == "" && method == model.MethodSSH {
		defaultKey := defaultSSHKeyPath()
		if defaultKey != "" {
			sshKeyPath = defaultKey
		}
	}
	if sshKeyPath != "" && !fileExists(sshKeyPath) {
		err := fmt.Errorf("ssh key not found: %s", sshKeyPath)
		log.ErrorContext(ctx, "ssh key missing", slogx.Err(err))
		return "", nil, "", "", err
	}

	var sshKeyID string

	log.DebugContext(
		ctx, "resolved settings", "method", method, "hosts", hosts, "cmd", cmdArgs, "ssh_key_set", sshKeyPath != "",
	)
	if method == model.MethodSSH && len(hosts) == 0 {
		err := errors.New("no hosts detected; pass a module path or add hosts to config")
		log.ErrorContext(ctx, "host resolution failed", slogx.Err(err))
		return "", nil, "", "", err
	}
	return method, hosts, sshKeyPath, sshKeyID, nil
}

// persistConfig persists configuration changes and, if requested, writes
// the path to the provided SSH key into the config (no copying, no encryption).
//
// Behavior:
//   - If rc.Save or cfg.CLI.AutoSaveSSHKey is set and rc.SSHKey is provided,
//     cfg.Auth.SSHKeyPath is set to the original rc.SSHKey (no file copy).
//   - Hosts are merged into cfg.Hosts when provided.
//   - If shouldSave is false, no config file is written.
func (a *App) persistConfig(ctx context.Context, rc model.RunOptions, cfgPath string, cfg config.Config, method model.AuthMethod, hosts []string, sshKeyPath string, sshKeyID string) (string, string, error) {
	const op = "app.persistConfig"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	shouldSave := rc.Save || (cfg.CLI.AutoSaveSSHKey && rc.SSHKey != "")
	changed := false

	if method != "" && method != cfg.Auth.Method {
		cfg.Auth.Method = method
		changed = true
	}

	// Instead of copying the key, just persist the original path when requested.
	if (rc.Save || cfg.CLI.AutoSaveSSHKey) && rc.SSHKey != "" {
		if rc.SSHKey != cfg.Auth.SSHKeyPath {
			cfg.Auth.SSHKeyPath = rc.SSHKey
			sshKeyPath = rc.SSHKey
			changed = true
		}
	}

	if len(hosts) > 0 {
		merged := host.MergeHosts(cfg.Hosts, hosts)
		if !host.SameHosts(cfg.Hosts, merged) {
			cfg.Hosts = merged
			changed = true
		}
	}

	if !shouldSave {
		log.DebugContext(ctx, "save skipped")
		return sshKeyPath, sshKeyID, nil
	}
	if !changed {
		log.DebugContext(ctx, "config unchanged")
		return sshKeyPath, sshKeyID, nil
	}
	if err := config.Save(ctx, cfgPath, cfg); err != nil {
		log.ErrorContext(ctx, "save config failed", "path", cfgPath, slogx.Err(err))
		return sshKeyPath, sshKeyID, err
	}
	log.InfoContext(ctx, "config saved", "path", cfgPath)
	return sshKeyPath, sshKeyID, nil
}

// runCommand prepares environment variables according to the chosen method
// (SSH/HTTPS), sets GOPRIVATE/GONOSUMDB for provided hosts, configures
// GIT_SSH_COMMAND to use a specific key when sshKeyPath is set, and executes
// the delegated command (cmdArgs) using runner.Command.
func (a *App) runCommand(ctx context.Context, cmdArgs []string, method model.AuthMethod, hosts []string, sshKeyPath string, sshKeyID string) error {
	const op = "app.runCommand"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	env := os.Environ()
	switch method {
	case model.MethodSSH:
		env = runner.AddGitSSHConfigEnv(ctx, env, hosts)
	case model.MethodHTTPS:
		env = runner.AddGitHTTPSConfigEnv(ctx, env, hosts)
	}
	if sshKeyPath != "" {
		env = runner.AddGitSSHKeyEnv(ctx, env, sshKeyPath)
	}
	if len(hosts) > 0 {
		env = runner.AddGoPrivateEnv(ctx, env, strings.Join(hosts, ","))
	}

	cmd := runner.Command(ctx, cmdArgs)
	cmd.Env = env
	cmd.Dir = cwdOrDefault()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	log.InfoContext(ctx, "command starting", "args", cmdArgs)
	if err := cmd.Run(); err != nil {
		log.ErrorContext(ctx, "command failed", slogx.Err(err))
		return err
	}
	log.InfoContext(ctx, "command completed")
	return nil
}

func newTraceID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "trace-unknown"
	}
	return fmt.Sprintf("%x", b[:])
}

func defaultSSHKeyPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	candidates := []string{
		filepath.Join(home, ".ssh", "id_ed25519"),
		filepath.Join(home, ".ssh", "id_rsa"),
	}
	for _, path := range candidates {
		if fileExists(path) {
			return path
		}
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// Package runner builds commands and environment settings for gopriv.
package runner

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"

	"github.com/salivare-io/slogx"
)

// Command builds an exec.Cmd for the given arguments.
func Command(ctx context.Context, args []string) *exec.Cmd {
	const op = "runner.Command"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	if len(args) == 0 {
		log.ErrorContext(ctx, "command args missing")
		return exec.Command("")
	}
	log.DebugContext(ctx, "command prepared", "args", args)
	return exec.Command(args[0], args[1:]...)
}

// AddGitSSHConfigEnv appends git config env vars that prefer SSH for the given hosts.
func AddGitSSHConfigEnv(ctx context.Context, env []string, hosts []string) []string {
	const op = "runner.AddGitSSHConfigEnv"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	if len(hosts) == 0 {
		log.DebugContext(ctx, "no hosts for ssh config")
		return env
	}
	count := len(hosts)
	out := stripEnvPrefix(env, "GIT_CONFIG_")
	out = append(out, fmt.Sprintf("GIT_CONFIG_COUNT=%d", count))
	for i, host := range hosts {
		out = append(out, fmt.Sprintf("GIT_CONFIG_KEY_%d=url.ssh://git@%s/.insteadOf", i, host))
		out = append(out, fmt.Sprintf("GIT_CONFIG_VALUE_%d=https://%s/", i, host))
	}
	log.DebugContext(ctx, "ssh git config applied", "hosts", hosts)
	return out
}

// AddGitHTTPSConfigEnv appends git config env vars that prefer HTTPS for the given hosts.
func AddGitHTTPSConfigEnv(ctx context.Context, env []string, hosts []string) []string {
	const op = "runner.AddGitHTTPSConfigEnv"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	if len(hosts) == 0 {
		log.DebugContext(ctx, "no hosts for https config")
		return env
	}
	count := len(hosts) * 2
	out := stripEnvPrefix(env, "GIT_CONFIG_")
	out = append(out, fmt.Sprintf("GIT_CONFIG_COUNT=%d", count))
	index := 0
	for _, host := range hosts {
		out = append(out, fmt.Sprintf("GIT_CONFIG_KEY_%d=url.https://%s/.insteadOf", index, host))
		out = append(out, fmt.Sprintf("GIT_CONFIG_VALUE_%d=ssh://git@%s/", index, host))
		index++
		out = append(out, fmt.Sprintf("GIT_CONFIG_KEY_%d=url.https://%s/.insteadOf", index, host))
		out = append(out, fmt.Sprintf("GIT_CONFIG_VALUE_%d=git@%s:", index, host))
		index++
	}
	log.DebugContext(ctx, "https git config applied", "hosts", hosts)
	return out
}

// AddGoPrivateEnv sets GOPRIVATE and GONOSUMDB for the provided hosts.
func AddGoPrivateEnv(ctx context.Context, env []string, hosts string) []string {
	const op = "runner.AddGoPrivateEnv"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	if hosts == "" {
		log.DebugContext(ctx, "no hosts for GOPRIVATE")
		return env
	}
	out := append([]string{}, env...)
	out = setEnv(out, "GOPRIVATE", hosts)
	out = setEnv(out, "GONOSUMDB", hosts)
	log.DebugContext(ctx, "GOPRIVATE configured", "hosts", hosts)
	return out
}

// AddGitSSHKeyEnv sets GIT_SSH_COMMAND to use the provided SSH key.
func AddGitSSHKeyEnv(ctx context.Context, env []string, keyPath string) []string {
	const op = "runner.AddGitSSHKeyEnv"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	clean := strings.TrimSpace(keyPath)
	if clean == "" {
		log.DebugContext(ctx, "ssh key empty")
		return env
	}
	out := append([]string{}, env...)
	out = setEnvReplace(out, "GIT_SSH_COMMAND", "ssh -i "+clean+" -o IdentitiesOnly=yes")
	log.DebugContext(ctx, "ssh key configured", "key", clean)
	return out
}

func setEnv(env []string, key string, value string) []string {
	for i, entry := range env {
		if strings.HasPrefix(entry, key+"=") {
			existing := strings.TrimPrefix(entry, key+"=")
			combined := mergeCSV(existing, value)
			env[i] = key + "=" + combined
			return env
		}
	}
	return append(env, key+"="+value)
}

func mergeCSV(existing string, addition string) string {
	if existing == "" {
		return addition
	}
	if addition == "" {
		return existing
	}
	return existing + "," + addition
}

func setEnvReplace(env []string, key string, value string) []string {
	for i, entry := range env {
		if strings.HasPrefix(entry, key+"=") {
			env[i] = key + "=" + value
			return env
		}
	}
	return append(env, key+"="+value)
}

func stripEnvPrefix(env []string, prefix string) []string {
	if prefix == "" {
		return append([]string{}, env...)
	}
	trimmed := make([]string, 0, len(env))
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			continue
		}
		trimmed = append(trimmed, entry)
	}
	return trimmed
}

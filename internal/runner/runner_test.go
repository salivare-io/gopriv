package runner

import (
	"context"
	"strings"
	"testing"
)

func TestAddGoPrivateEnv(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name string
		env  []string
		add  string
		want string
	}{
		{
			name: "empty env",
			env:  []string{},
			add:  "github.com",
			want: "github.com",
		},
		{
			name: "merge existing",
			env:  []string{"GOPRIVATE=gitlab.com"},
			add:  "github.com",
			want: "gitlab.com,github.com",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := AddGoPrivateEnv(ctx, tc.env, tc.add)
			val := getEnv(got, "GOPRIVATE")
			if val != tc.want {
				t.Fatalf("GOPRIVATE = %q, want %q", val, tc.want)
			}
		})
	}
}

func TestAddGitSSHConfigEnv(t *testing.T) {
	ctx := context.Background()
	env := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=foo", "GIT_CONFIG_VALUE_0=bar"}

	got := AddGitSSHConfigEnv(ctx, env, []string{"github.com"})
	if hasEnvPrefix(got, "GIT_CONFIG_KEY_0=foo") {
		t.Fatalf("expected old GIT_CONFIG entries to be stripped")
	}
	if getEnv(got, "GIT_CONFIG_COUNT") != "1" {
		t.Fatalf("GIT_CONFIG_COUNT = %q, want %q", getEnv(got, "GIT_CONFIG_COUNT"), "1")
	}
	if !hasEnvPrefix(got, "GIT_CONFIG_KEY_0=url.ssh://git@github.com/.insteadOf") {
		t.Fatalf("missing ssh insteadOf key")
	}
}

func TestAddGitHTTPSConfigEnv(t *testing.T) {
	ctx := context.Background()
	got := AddGitHTTPSConfigEnv(ctx, []string{}, []string{"github.com"})
	if getEnv(got, "GIT_CONFIG_COUNT") != "2" {
		t.Fatalf("GIT_CONFIG_COUNT = %q, want %q", getEnv(got, "GIT_CONFIG_COUNT"), "2")
	}
	if !hasEnvPrefix(got, "GIT_CONFIG_VALUE_0=ssh://git@github.com/") {
		t.Fatalf("missing https mapping from ssh")
	}
	if !hasEnvPrefix(got, "GIT_CONFIG_VALUE_1=git@github.com:") {
		t.Fatalf("missing https mapping from git@")
	}
}

func TestAddGitSSHKeyEnv(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name string
		env  []string
		key  string
		want string
	}{
		{
			name: "set key",
			env:  []string{},
			key:  "/tmp/id_rsa",
			want: "ssh -i /tmp/id_rsa -o IdentitiesOnly=yes",
		},
		{
			name: "trim key",
			env:  []string{"GIT_SSH_COMMAND=ssh -i old"},
			key:  "  /tmp/id_ed25519  ",
			want: "ssh -i /tmp/id_ed25519 -o IdentitiesOnly=yes",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := AddGitSSHKeyEnv(ctx, tc.env, tc.key)
			val := getEnv(got, "GIT_SSH_COMMAND")
			if val != tc.want {
				t.Fatalf("GIT_SSH_COMMAND = %q, want %q", val, tc.want)
			}
		})
	}
}

func getEnv(env []string, key string) string {
	for _, entry := range env {
		if strings.HasPrefix(entry, key+"=") {
			return strings.TrimPrefix(entry, key+"=")
		}
	}
	return ""
}

func hasEnvPrefix(env []string, prefix string) bool {
	for _, entry := range env {
		if strings.HasPrefix(entry, prefix) {
			return true
		}
	}
	return false
}

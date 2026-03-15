package host

import (
	"context"
	"reflect"
	"testing"
)

func TestExtractHosts(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "https url",
			args: []string{"go", "get", "https://github.com/org/repo"},
			want: []string{"github.com"},
		},
		{
			name: "ssh url",
			args: []string{"go", "get", "ssh://git@github.com/org/repo"},
			want: []string{"github.com"},
		},
		{
			name: "git at",
			args: []string{"go", "get", "git@github.com:org/repo"},
			want: []string{"github.com"},
		},
		{
			name: "module path",
			args: []string{"go", "get", "github.com/org/repo"},
			want: []string{"github.com"},
		},
		{
			name: "multiple hosts",
			args: []string{"go", "get", "github.com/org/repo", "gitlab.com/org/repo"},
			want: []string{"github.com", "gitlab.com"},
		},
		{
			name: "flags ignored",
			args: []string{"go", "get", "-u", "github.com/org/repo"},
			want: []string{"github.com"},
		},
		{
			name: "dedupe",
			args: []string{"go", "get", "github.com/org/repo", "https://github.com/other/repo"},
			want: []string{"github.com"},
		},
		{
			name: "unknown token",
			args: []string{"go", "get", "not-a-host"},
			want: []string{},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractHosts(ctx, tc.args)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ExtractHosts() = %v, want %v", got, tc.want)
			}
		})
	}
}

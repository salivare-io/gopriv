// Package host parses repository hosts from CLI arguments.
package host

import (
	"context"
	"log/slog"
	"net/url"
	"sort"
	"strings"

	"github.com/salivare-io/slogx"
)

// ExtractHosts parses command arguments and returns unique repository hosts.
func ExtractHosts(ctx context.Context, args []string) []string {
	const op = "host.ExtractHosts"
	log := slogx.FromContext(ctx).With(slog.String("op", op))

	set := map[string]struct{}{}
	for _, arg := range args {
		if arg == "--" {
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		h := parseHost(arg)
		if h == "" {
			continue
		}
		set[h] = struct{}{}
	}
	list := setToSortedList(set)
	log.DebugContext(ctx, "hosts extracted", "count", len(list), "hosts", list)
	return list
}

// MergeHosts merges and de-duplicates existing and additional hosts.
func MergeHosts(existing []string, additional []string) []string {
	set := map[string]struct{}{}
	for _, h := range existing {
		if h != "" {
			set[h] = struct{}{}
		}
	}
	for _, h := range additional {
		if h != "" {
			set[h] = struct{}{}
		}
	}
	return setToSortedList(set)
}

// SameHosts reports whether two host lists contain the same values.
func SameHosts(a []string, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	as := append([]string(nil), a...)
	bs := append([]string(nil), b...)
	sort.Strings(as)
	sort.Strings(bs)
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

func parseHost(arg string) string {
	clean := strings.TrimSpace(arg)
	if clean == "" {
		return ""
	}
	clean = strings.TrimSuffix(clean, "/")

	if strings.HasPrefix(clean, "git@") {
		parts := strings.SplitN(strings.TrimPrefix(clean, "git@"), ":", 2)
		return parts[0]
	}
	if strings.HasPrefix(clean, "ssh://") || strings.HasPrefix(clean, "https://") || strings.HasPrefix(clean, "http://") {
		u, err := url.Parse(clean)
		if err != nil {
			return ""
		}
		return u.Hostname()
	}
	if strings.Contains(clean, "@") {
		clean = strings.SplitN(clean, "@", 2)[0]
	}
	if strings.Contains(clean, "/") {
		parts := strings.SplitN(clean, "/", 2)
		if strings.Contains(parts[0], ".") {
			return parts[0]
		}
	}
	return ""
}

func setToSortedList(set map[string]struct{}) []string {
	list := make([]string, 0, len(set))
	for h := range set {
		list = append(list, h)
	}
	sort.Strings(list)
	return list
}

// Package logging configures slogx logging for gopriv.
package logging

import (
	"log/slog"

	"github.com/salivare-io/slogx"
)

// Setup builds a slogx logger. When debug is false, returns a nop logger
// that discards all logs. When debug is true, returns a logger with Debug level.
func Setup(debug bool) *slogx.Logger {
	if !debug {
		// No-op logger: calls to Info/Debug/etc. are no-ops.
		return slogx.NewNop()
	}

	// Debug logger for verbose output.
	return slogx.New(
		slogx.WithLevel(slog.LevelDebug),
	)
}

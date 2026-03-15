// Package main provides the gopriv CLI entrypoint.
package main

import (
	"fmt"
	"os"

	"github.com/salivare-io/gopriv/internal/app"
	"github.com/salivare-io/gopriv/internal/logging"
	"github.com/salivare-io/gopriv/internal/model"
)

func main() {
	logger := logging.Setup(hasDebugFlag(os.Args[1:]))
	if err := app.New(logger).Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func hasDebugFlag(args []string) bool {
	for _, arg := range args {
		if arg == "--"+model.FlagDebugLong || arg == "-"+model.FlagDebugShort {
			return true
		}
	}
	return false
}

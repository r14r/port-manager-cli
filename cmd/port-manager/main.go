package main

import (
	"fmt"
	"os"

	"github.com/port-manager/port-manager-cli/src/cli"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "0.0.1"

func main() {
	cmd := cli.NewRootCmd(version)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

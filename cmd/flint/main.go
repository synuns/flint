package main

import (
	"os"

	"github.com/synuns/flint/lib/cli"
	"github.com/synuns/flint/lib/mcp"
)

func main() {
	mcp.Configure(mcp.Config{
		Version:      cli.VersionString(),
		RunWithStore: cli.RunWithStore,
		OpenStore:    cli.OpenServerStore,
		Register:     cli.RegisterMCPServer,
	})
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout))
}

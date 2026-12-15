package main

import (
	"context"
	"fmt"
	"k3s-from-scratch/pkg/cli/agent"
	"k3s-from-scratch/pkg/cli/cmds"
	"k3s-from-scratch/pkg/cli/server"
	"os"
)

func main() {
	ctx := context.Background()
	app := cmds.NewApp(server.Run, agent.Run)
	if err := app.RunContext(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

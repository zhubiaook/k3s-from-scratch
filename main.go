package main

import (
	"context"
	"fmt"
	"k3s-from-scratch/pkg/cli/agent"
	"k3s-from-scratch/pkg/cli/cmds"
	"k3s-from-scratch/pkg/cli/server"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app := cmds.NewApp(server.Run, agent.Run)
	if err := app.RunContext(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

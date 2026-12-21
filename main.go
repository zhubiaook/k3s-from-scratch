package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/server"
	"github.com/zhubiaook/k3s-from-scratch/pkg/configfilearg"
)

func main() {
	app := cmds.NewApp()

	app.Commands = []*cli.Command{
		cmds.NewServerCommand(server.Run()),
		cmds.NewAgentCommand(agent.Run()),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, configfilearg.MustParse(os.Args)); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

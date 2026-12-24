package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/server"
	"github.com/zhubiaook/k3s-from-scratch/pkg/configfilearg"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/executor"
	"github.com/zhubiaook/k3s-from-scratch/pkg/executor/embed"
	"github.com/zhubiaook/k3s-from-scratch/pkg/signals"
)

func initExecutor(af cli.ActionFunc) cli.ActionFunc {
	executor.Set(embed.New())
	return af
}

func main() {
	app := cmds.NewApp()

	app.Commands = []*cli.Command{
		cmds.NewServerCommand(initExecutor(server.Run())),
		cmds.NewAgentCommand(initExecutor(agent.Run())),
	}

	if err := app.Run(signals.SetupSignalContext(), configfilearg.MustParse(os.Args)); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

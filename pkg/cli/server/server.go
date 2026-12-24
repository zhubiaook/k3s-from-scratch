package server

import (
	"context"
	"fmt"
	"time"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/server"
	"github.com/zhubiaook/k3s-from-scratch/pkg/signals"
)

func Run() cli.ActionFunc {
	return run()
}

func run() cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if _, err := fmt.Fprintln(cmd.Writer, "role=server"); err != nil {
			return err
		}
		defer func() {
			<-ctx.Done()
			signals.RequestShutdown(nil)
			time.Sleep(1 * time.Second)
		}()

		if !cmds.ServerConfig.DisableAgent {
			if err := agent.Run(ctx, cmd.Writer, &cmds.AgentConfig); err != nil {
				return err
			}
		}
		return server.StartServer(ctx, cmd.Writer, &cmds.ServerConfig)
	}
}

package server

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/server"
	"golang.org/x/sync/errgroup"
)

func Run() cli.ActionFunc {
	return run()
}

func run() cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if _, err := fmt.Fprintln(cmd.Writer, "role=server"); err != nil {
			return err
		}

		g, ctx := errgroup.WithContext(ctx)

		if !cmds.ServerConfig.DisableAgent {
			g.Go(func() error { return agent.Run(ctx, cmd.Writer, &cmds.AgentConfig) })
		}
		g.Go(func() error { return server.StartServer(ctx, cmd.Writer, &cmds.ServerConfig) })

		return g.Wait()
	}
}

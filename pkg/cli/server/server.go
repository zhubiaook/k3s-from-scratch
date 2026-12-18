package server

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/server"
)

func Run() cli.ActionFunc {
	return run()
}

func run() cli.ActionFunc {
	return func(_ context.Context, cmd *cli.Command) error {
		if _, err := fmt.Fprintln(cmd.Writer, "role=server"); err != nil {
			return err
		}
		if !cmds.ServerConfig.DisableAgent {
			if err := agent.Run(cmd.Writer); err != nil {
				return err
			}
		}
		if err := server.StartServer(cmd.Writer); err != nil {
			return err
		}
		return nil
	}
}

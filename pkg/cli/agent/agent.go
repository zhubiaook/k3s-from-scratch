package agent

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
)

func Run() cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if _, err := fmt.Fprintln(cmd.Writer, "role=agent"); err != nil {
			return err
		}
		if err := agent.Run(ctx, cmd.Writer, &cmds.AgentConfig); err != nil {
			return err
		}
		return nil
	}
}

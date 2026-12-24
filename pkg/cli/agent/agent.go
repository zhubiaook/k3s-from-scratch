package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/signals"
)

func Run() cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if _, err := fmt.Fprintln(cmd.Writer, "role=agent"); err != nil {
			return err
		}
		defer func() {
			<-ctx.Done()
			signals.RequestShutdown(nil)
			time.Sleep(time.Second)
		}()

		if err := agent.Run(ctx, cmd.Writer, &cmds.AgentConfig); err != nil {
			return err
		}
		return nil
	}
}

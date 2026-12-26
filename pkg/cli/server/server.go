package server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/urfave/cli/v3"
	"github.com/zhubiaook/k3s-from-scratch/pkg/agent"
	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/server"
	"github.com/zhubiaook/k3s-from-scratch/pkg/signals"
)

func Run(ctx context.Context, cmd *cli.Command) error {
	if _, err := fmt.Fprintln(cmd.Writer, "role=server"); err != nil {
		return err
	}
	return run(ctx)
}

func run(ctx context.Context) error {
	wg := &sync.WaitGroup{}
	defer func() {
		<-ctx.Done()
		signals.RequestShutdown(nil)
		time.Sleep(1 * time.Second)
		wg.Wait()
	}()

	if err := server.PrepareServer(ctx, wg); err != nil {
		return err
	}

	if !cmds.ServerConfig.DisableAgent {
		if err := agent.Run(ctx, &cmds.AgentConfig); err != nil {
			return err
		}
	}
	return server.StartServer(ctx, &cmds.ServerConfig)
}

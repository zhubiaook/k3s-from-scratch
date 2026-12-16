package agent

import (
	"context"
	"fmt"
	"golang.org/x/sync/errgroup"
	"k3s-from-scratch/pkg/agent"
	"k3s-from-scratch/pkg/agent/tunnel"
	"k3s-from-scratch/pkg/clientaccess"
	"k3s-from-scratch/pkg/configfilearg"
	"k3s-from-scratch/pkg/daemons/executor"
	"k3s-from-scratch/pkg/executor/embed"

	"github.com/urfave/cli/v2"
)

func Run(c *cli.Context) error {
	cfg, err := configfilearg.Load(c)
	if err != nil {
		return err
	}
	if c.Bool("print-config") {
		return cfg.Print(c)
	}
	_, err = fmt.Fprintln(c.App.Writer, "role=agent")
	if err != nil {
		return err
	}
	if cfg.Server == "" {
		return fmt.Errorf("--server is required for registration")
	}
	state, err := clientaccess.Join(c.Context, cfg)
	if err != nil {
		return fmt.Errorf("join: %w", err)
	}
	fmt.Fprintf(c.App.Writer, "registered=%s cluster=%s\n", cfg.NodeName, state.ID)
	runner := &executor.Process{Writer: c.App.Writer, Commands: map[string]executor.Command{}}
	if err := agent.Configure(cfg, runner); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(c.Context)
	defer cancel()
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		defer cancel()
		return tunnel.Run(ctx, state.Supervisor, state.Headers, state.TLS, cfg.NodeName)
	})
	group.Go(func() error { defer cancel(); return executor.Supervise(ctx, embed.New(runner), agent.Components()) })
	return group.Wait()
}

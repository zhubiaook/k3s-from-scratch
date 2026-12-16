package agent

import (
	"fmt"
	"k3s-from-scratch/pkg/agent/tunnel"
	"k3s-from-scratch/pkg/clientaccess"
	"k3s-from-scratch/pkg/configfilearg"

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
	return tunnel.Run(c.Context, state.Supervisor, state.Headers, state.TLS, cfg.NodeName)
}

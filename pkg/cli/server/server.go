package server

import (
	"fmt"
	"k3s-from-scratch/pkg/configfilearg"

	"github.com/urfave/cli/v2"
	"k3s-from-scratch/pkg/server"
)

func Run(c *cli.Context) error {
	cfg, err := configfilearg.Load(c)
	if err != nil {
		return err
	}
	if c.Bool("print-config") {
		return cfg.Print(c)
	}
	_, err = fmt.Fprintln(c.App.Writer, "role=server")
	if err != nil {
		return err
	}
	return server.StartServer(c.Context, c.App.Writer, cfg)
}

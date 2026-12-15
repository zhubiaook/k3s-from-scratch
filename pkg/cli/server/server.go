package server

import (
	"fmt"

	"github.com/urfave/cli/v2"
	"k3s-from-scratch/pkg/server"
)

func Run(c *cli.Context) error {
	_, err := fmt.Fprintln(c.App.Writer, "role=server")
	if err != nil {
		return err
	}
	return server.StartServer(c.Context, c.App.Writer)
}

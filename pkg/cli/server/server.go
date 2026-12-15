package server

import (
	"fmt"
	"github.com/urfave/cli/v2"
)

func Run(c *cli.Context) error { _, err := fmt.Fprintln(c.App.Writer, "role=server"); return err }

package agent

import (
	"fmt"

	"github.com/urfave/cli/v2"
	"k3s-from-scratch/pkg/agent"
)

func Run(c *cli.Context) error {
	_, err := fmt.Fprintln(c.App.Writer, "role=agent")
	if err != nil {
		return err
	}
	return agent.Run(c.Context, c.App.Writer)
}

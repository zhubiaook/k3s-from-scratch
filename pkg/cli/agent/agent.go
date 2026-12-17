package agent

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func Run() cli.ActionFunc {
	return func(_ context.Context, cmd *cli.Command) error {
		_, err := fmt.Fprintln(cmd.Writer, "role=server")
		return err
	}
}

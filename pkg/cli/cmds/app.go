package cmds

import "github.com/urfave/cli/v2"

func NewApp(server, agent cli.ActionFunc) *cli.App {
	return &cli.App{Name: "k3s", Usage: "Explore cluster startup", HideVersion: true,
		Commands: []*cli.Command{
			{Name: "server", Usage: "Start the control plane and local agent", Action: server},
			{Name: "agent", Usage: "Start a worker", Action: agent},
		}}
}

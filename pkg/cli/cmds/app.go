package cmds

import (
	_ "embed"
	"strings"

	"github.com/urfave/cli/v2"
)

//go:embed help.txt
var help string

func NewApp(server, agent cli.ActionFunc) *cli.App {
	usage := strings.Split(help, "\n")
	return &cli.App{
		Name: "k3s", Usage: usage[0], HideVersion: true,
		Commands: []*cli.Command{
			{Name: "server", Usage: usage[1], Action: server},
			{Name: "agent", Usage: usage[2], Action: agent},
		},
	}
}

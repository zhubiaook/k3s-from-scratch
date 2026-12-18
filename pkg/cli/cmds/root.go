package cmds

import (
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
)

var (
	appName      = filepath.Base(os.Args[0])
	ServerConfig Server
)

type Server struct {
	DisableAgent bool
}

func NewApp() *cli.Command {
	return &cli.Command{
		Name:  appName,
		Usage: "Kubernetes, but small and simple",
	}
}

func NewServerCommand(action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "server",
		Usage:  "Run management server",
		Action: action,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "disable-agent",
				Usage:       "Do not run a local agent and register a local kubelet",
				Destination: &ServerConfig.DisableAgent,
			},
		},
	}
}

func NewAgentCommand(action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "agent",
		Usage:  "Run node agent",
		Action: action,
	}
}

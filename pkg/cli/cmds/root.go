package cmds

import (
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
)

var (
	appName = filepath.Base(os.Args[0])
)

func NewApp() *cli.Command {
	return &cli.Command{
		Name:  appName,
		Usage: "Kubernetes, but small and simple",
	}
}

func NewServerCommand(af cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "server",
		Usage:  "Run management server",
		Action: af,
	}
}

func NewAgentCommand(action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "agent",
		Usage:  "Run node agent",
		Action: action,
	}
}

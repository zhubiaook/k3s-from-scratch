package cmds

import (
	"github.com/urfave/cli/v3"
)

var (
	ServerConfig Server
	DataDirFlag  = &cli.StringFlag{
		Name:        "data-dir",
		Aliases:     []string{"d"},
		Usage:       "(data) Folder to hold state default /var/lib/rancher/k3s or ${HOME}/.rancher/k3s if not root",
		Destination: &ServerConfig.DataDir,
		Sources:     cli.EnvVars("K3S_DATA_DIR"),
	}
)

var serverFlags = []cli.Flag{
	ConfigFlag,
	NodeNameFlag,
	DataDirFlag,
	BindAddressFlag,

	&cli.BoolFlag{
		Name:        "disable-agent",
		Usage:       "Do not run a local agent and register a local kubelet",
		Destination: &ServerConfig.DisableAgent,
	},
	&cli.IntFlag{
		Name:        "https-listen-port",
		Usage:       "(listener) HTTPS listen port",
		Value:       6443,
		Destination: &ServerConfig.HTTPSPort,
	},
}

type Server struct {
	DisableAgent bool
	DataDir      string
	HTTPSPort    int
}

func NewServerCommand(action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "server",
		Usage:  "Run management server",
		Action: action,
		Flags:  serverFlags,
	}
}

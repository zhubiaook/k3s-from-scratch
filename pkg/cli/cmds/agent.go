package cmds

import (
	"github.com/urfave/cli/v3"
)

var (
	AgentConfig  Agent
	NodeNameFlag = &cli.StringFlag{
		Name:        "node-name",
		Usage:       "(agent/node) Node name",
		Sources:     cli.EnvVars("K3S_NODE_NAME"),
		Destination: &AgentConfig.NodeName,
	}

	BindAddressFlag = &cli.StringFlag{
		Name:        "bind-address",
		Usage:       "(listener) k3s bind address (default: 0.0.0.0)",
		Destination: &AgentConfig.BindAddress,
		Value:       "0.0.0.0",
	}
)

var agentFlags = []cli.Flag{
	ConfigFlag,
	NodeNameFlag,
	DataDirFlag,
	BindAddressFlag,

	&cli.StringFlag{
		Name:        "server",
		Aliases:     []string{"s"},
		Usage:       "(cluster) Server to connect to",
		Sources:     cli.EnvVars("K3S_URL"),
		Destination: &AgentConfig.ServerURL,
	},
}

type Agent struct {
	NodeName    string
	ServerURL   string
	BindAddress string
}

func NewAgentCommand(action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "agent",
		Usage:  "Run node agent",
		Action: action,
		Flags:  agentFlags,
	}
}

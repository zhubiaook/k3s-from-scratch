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
)

var agentFlags = []cli.Flag{
	ConfigFlag,
	NodeNameFlag,
	DataDirFlag,
	&cli.StringFlag{
		Name:        "server",
		Aliases:     []string{"s"},
		Usage:       "(cluster) Server to connect to",
		Sources:     cli.EnvVars("K3S_URL"),
		Destination: &AgentConfig.ServerURL,
	},
}

type Agent struct {
	NodeName  string
	ServerURL string
}

func NewAgentCommand(action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "agent",
		Usage:  "Run node agent",
		Action: action,
		Flags:  agentFlags,
	}
}

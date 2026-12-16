package cmds

import (
	_ "embed"
	"k3s-from-scratch/pkg/cli/operations"
	"k3s-from-scratch/pkg/etcd"
	"strings"

	"github.com/urfave/cli/v2"
	"k3s-from-scratch/pkg/kubectl"
)

//go:embed help.txt
var help string

func NewApp(server, agent cli.ActionFunc) *cli.App {
	usage := strings.Split(help, "\n")
	return &cli.App{
		Name: "k3s", Usage: usage[0], HideVersion: true,
		Commands: []*cli.Command{
			etcd.SnapshotCommand(),
			operations.Command(),
			{Name: "kubectl", Usage: usage[11], SkipFlagParsing: true, Action: kubectl.Run},
			{Name: "server", Usage: usage[1], Flags: flags(usage), Action: server},
			{Name: "agent", Usage: usage[2], Flags: flags(usage), Action: agent},
		},
	}
}

func flags(usage []string) []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{Name: "etcd-members", EnvVars: []string{"K3S_ETCD_MEMBERS"}, Usage: usage[15]},
		&cli.StringFlag{Name: "server-role", EnvVars: []string{"K3S_SERVER_ROLE"}, Usage: usage[14]},
		&cli.StringFlag{Name: "datastore-endpoint", EnvVars: []string{"K3S_DATASTORE_ENDPOINT"}, Usage: usage[13]},
		&cli.StringFlag{Name: "node-ip", EnvVars: []string{"K3S_NODE_IP"}, Usage: usage[12]},
		&cli.StringFlag{Name: "ca-file", EnvVars: []string{"K3S_CA_FILE"}, Usage: usage[10]},
		&cli.StringFlag{Name: "server", EnvVars: []string{"K3S_SERVER"}, Usage: usage[9]},
		&cli.StringFlag{Name: "token", EnvVars: []string{"K3S_TOKEN"}, Usage: usage[8]},
		&cli.StringFlag{Name: "listen", EnvVars: []string{"K3S_LISTEN"}, Usage: usage[7]},
		&cli.StringFlag{Name: "config", EnvVars: []string{"K3S_CONFIG_FILE"}, Usage: usage[3]},
		&cli.StringFlag{Name: "node-name", EnvVars: []string{"K3S_NODE_NAME"}, Usage: usage[4]},
		&cli.StringFlag{Name: "data-dir", EnvVars: []string{"K3S_DATA_DIR"}, Usage: usage[5]},
		&cli.BoolFlag{Name: "print-config", Usage: usage[6]},
	}
}

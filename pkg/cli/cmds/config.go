package cmds

import "github.com/urfave/cli/v3"

var (
	// ConfigFlag is here to show to the user, but the actually processing is done by configfileargs before
	// call urfave
	ConfigFlag = &cli.StringFlag{
		Name:    "config",
		Aliases: []string{"c"},
		Usage:   "(config) Load configuration from `FILE`",
		Sources: cli.EnvVars("K3S_CONFIG_FILE"),
		Value:   "/etc/rancher/k3s/config.yaml",
	}
)

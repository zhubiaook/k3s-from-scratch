package configfilearg

import (
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v2"
	"sigs.k8s.io/yaml"
)

type Config struct {
	NodeIP   string `json:"node-ip"`
	CAFile   string `json:"ca-file"`
	Server   string `json:"server"`
	Token    string `json:"token"`
	Listen   string `json:"listen"`
	NodeName string `json:"node-name"`
	DataDir  string `json:"data-dir"`
}

// Load overlays explicit flags and environment values on top of file defaults.
func Load(c *cli.Context) (Config, error) {
	cfg := Config{NodeIP: "", CAFile: "", Server: "", Token: "", Listen: "127.0.0.1:6443", NodeName: "local", DataDir: ".local/k3s"}
	if c.Args().Present() {
		return cfg, fmt.Errorf("unexpected argument %q", c.Args().First())
	}
	if path := c.String("config"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return cfg, fmt.Errorf("read config: %w", err)
		}
		if err := yaml.UnmarshalStrict(data, &cfg); err != nil {
			return cfg, fmt.Errorf("parse config: %w", err)
		}
	}
	if c.IsSet("listen") {
		cfg.Listen = c.String("listen")
	}
	if c.IsSet("token") {
		cfg.Token = c.String("token")
	}
	if c.IsSet("server") {
		cfg.Server = c.String("server")
	}
	if c.IsSet("ca-file") {
		cfg.CAFile = c.String("ca-file")
	}
	if c.IsSet("node-ip") {
		cfg.NodeIP = c.String("node-ip")
	}
	if c.IsSet("node-name") {
		cfg.NodeName = c.String("node-name")
	}
	if c.IsSet("data-dir") {
		cfg.DataDir = c.String("data-dir")
	}
	if strings.TrimSpace(cfg.NodeName) == "" || strings.TrimSpace(cfg.DataDir) == "" {
		return cfg, fmt.Errorf("node-name and data-dir must be nonempty")
	}
	return cfg, nil
}

func (cfg Config) Print(c *cli.Context) error {
	_, err := fmt.Fprintf(c.App.Writer, "node-name=%s\ndata-dir=%s\n", cfg.NodeName, cfg.DataDir)
	return err
}

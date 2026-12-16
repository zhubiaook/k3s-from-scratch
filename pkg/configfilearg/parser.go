package configfilearg

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/urfave/cli/v2"
	"sigs.k8s.io/yaml"
)

type Config struct {
	EtcdMembers       string `json:"etcd-members"`
	ServerRole        string `json:"server-role"`
	DatastoreEndpoint string `json:"datastore-endpoint"`
	NodeIP            string `json:"node-ip"`
	CAFile            string `json:"ca-file"`
	Server            string `json:"server"`
	Token             string `json:"token"`
	Listen            string `json:"listen"`
	NodeName          string `json:"node-name"`
	DataDir           string `json:"data-dir"`
}

// Load overlays explicit flags and environment values on top of file defaults.
func Load(c *cli.Context) (Config, error) {
	cfg := Config{EtcdMembers: "", ServerRole: "full", DatastoreEndpoint: "", NodeIP: "", CAFile: "", Server: "", Token: "", Listen: "127.0.0.1:6443", NodeName: "local", DataDir: ".local/k3s"}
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
	if c.IsSet("datastore-endpoint") {
		cfg.DatastoreEndpoint = c.String("datastore-endpoint")
	}
	if c.IsSet("server-role") {
		cfg.ServerRole = c.String("server-role")
	}
	if c.IsSet("etcd-members") {
		cfg.EtcdMembers = c.String("etcd-members")
	}
	if c.IsSet("node-name") {
		cfg.NodeName = c.String("node-name")
	}
	if c.IsSet("data-dir") {
		cfg.DataDir = c.String("data-dir")
	}
	if cfg.ServerRole != "full" && cfg.ServerRole != "control" && cfg.ServerRole != "init" {
		return cfg, fmt.Errorf("invalid server role")
	}
	if cfg.DatastoreEndpoint != "" {
		u, err := url.Parse(cfg.DatastoreEndpoint)
		if err != nil || u.Hostname() == "" || u.Port() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || (u.Scheme != "http" && u.Scheme != "https") {
			return cfg, fmt.Errorf("invalid datastore endpoint")
		}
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

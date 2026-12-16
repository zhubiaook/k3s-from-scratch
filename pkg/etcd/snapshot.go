package etcd

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/urfave/cli/v2"
	"go.etcd.io/etcd/client/pkg/v3/transport"
	client "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/snapshot"
	restore "go.etcd.io/etcd/etcdutl/v3/snapshot"
	"go.uber.org/zap"
)

func Client(dir, ip string) (client.Config, error) {
	base := filepath.Join(dir, "tls", "etcd")
	info := transport.TLSInfo{TrustedCAFile: filepath.Join(base, "ca.crt"), CertFile: filepath.Join(base, "member.crt"), KeyFile: filepath.Join(base, "member.key")}
	tls, err := info.ClientConfig()
	if err != nil {
		return client.Config{}, err
	}
	return client.Config{Endpoints: []string{"https://" + net.JoinHostPort(ip, "2379")}, TLS: tls, DialTimeout: 5 * time.Second}, nil
}

func Save(ctx context.Context, dir, ip, path string) error {
	cfg, err := Client(dir, ip)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(path), ".snapshot-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "snapshot.db")
	if _, err := snapshot.SaveWithVersion(ctx, zap.NewNop(), cfg, file); err != nil {
		return fmt.Errorf("save snapshot: %w", err)
	}
	return os.Link(file, path)
}

func Restore(path, dir, name, ip string) error {
	if net.ParseIP(ip).To4() == nil || name == "" {
		return fmt.Errorf("expected node name and IPv4")
	}
	dest := filepath.Join(dir, "db", "etcd")
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return fmt.Errorf("restore requires a new directory: %s", dest)
	}
	peer := "https://" + net.JoinHostPort(ip, "2380")
	return restore.NewV3(zap.NewNop()).Restore(restore.RestoreConfig{
		SnapshotPath: path, OutputDataDir: dest, Name: name, PeerURLs: []string{peer}, InitialCluster: name + "=" + peer, InitialClusterToken: "k3s-course", RevisionBump: 1000000000, MarkCompacted: true,
	})
}

func SnapshotCommand() *cli.Command {
	return &cli.Command{Name: "etcd-snapshot", Usage: "Save or restore a single-member snapshot / 保存快照或恢复为单成员集群", ArgsUsage: "save|restore FILE", Flags: []cli.Flag{
		&cli.StringFlag{Name: "data-dir", Value: ".local/k3s", Usage: "Data directory / 数据目录"},
		&cli.StringFlag{Name: "node-ip", Required: true, Usage: "Member IPv4 / 成员 IPv4 地址"},
		&cli.StringFlag{Name: "node-name", Value: "local", Usage: "Restore member name / 恢复成员名称"},
	}, Action: func(c *cli.Context) error {
		if c.NArg() != 2 {
			return fmt.Errorf("expected save|restore FILE / 需要 save|restore 文件路径")
		}
		dir, ip, path := c.String("data-dir"), c.String("node-ip"), c.Args().Get(1)
		switch c.Args().First() {
		case "save":
			return Save(c.Context, dir, ip, path)
		case "restore":
			return Restore(path, dir, c.String("node-name"), ip)
		default:
			return fmt.Errorf("expected save or restore / 需要 save 或 restore")
		}
	}}
}

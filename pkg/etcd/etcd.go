package etcd

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"time"

	"go.etcd.io/etcd/client/pkg/v3/transport"
	"go.etcd.io/etcd/server/v3/embed"
)

type Member struct {
	Endpoint string
	server   *embed.Etcd
}

func (m *Member) Close() { m.server.Close() }

func configuration(dir, name, ip, members string) (*embed.Config, error) {
	if net.ParseIP(ip).To4() == nil || name == "" || members == "" {
		return nil, fmt.Errorf("expected member name, IPv4 and initial cluster")
	}
	cfg := embed.NewConfig()
	cfg.Name = name
	cfg.Dir = filepath.Join(dir, "db", "etcd")
	cfg.LogLevel = "warn"
	cfg.InitialCluster = members
	cfg.InitialClusterToken = "k3s-course"
	cfg.ListenPeerUrls = []url.URL{{Scheme: "https", Host: net.JoinHostPort(ip, "2380")}}
	cfg.AdvertisePeerUrls = cfg.ListenPeerUrls
	cfg.ListenClientUrls = []url.URL{{Scheme: "https", Host: net.JoinHostPort(ip, "2379")}}
	cfg.AdvertiseClientUrls = cfg.ListenClientUrls
	tls := filepath.Join(dir, "tls", "etcd")
	cfg.ClientTLSInfo = transport.TLSInfo{TrustedCAFile: filepath.Join(tls, "ca.crt"), CertFile: filepath.Join(tls, "member.crt"), KeyFile: filepath.Join(tls, "member.key"), ClientCertAuth: true}
	cfg.PeerTLSInfo = cfg.ClientTLSInfo
	return cfg, nil
}

// Start transfers ownership of all embedded workers to the returned Member.
// The server defers Close until its Kubernetes commands have stopped.
func Start(ctx context.Context, dir, name, ip, members string) (*Member, error) {
	cfg, err := configuration(dir, name, ip, members)
	if err != nil {
		return nil, err
	}
	server, err := embed.StartEtcd(cfg)
	if err != nil {
		return nil, fmt.Errorf("start etcd: %w", err)
	}
	select {
	case <-server.Server.ReadyNotify():
		return &Member{Endpoint: cfg.AdvertiseClientUrls[0].String(), server: server}, nil
	case <-ctx.Done():
		err = ctx.Err()
	case err = <-server.Err():
	case <-time.After(80 * time.Second):
		err = fmt.Errorf("timed out waiting for quorum")
	}
	server.Close()
	return nil, fmt.Errorf("etcd readiness: %w", err)
}

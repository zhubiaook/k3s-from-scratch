package cluster

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/k3s-io/kine/pkg/drivers"
	"github.com/k3s-io/kine/pkg/drivers/sqlite"
	"github.com/k3s-io/kine/pkg/server"
	"google.golang.org/grpc"
)

type Store struct {
	Endpoint string
	close    func()
}

func (s *Store) Close() { s.close() }

// Open exposes a private loopback etcd API over a persistent SQLite file.
func Open(parent context.Context, dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	var wg sync.WaitGroup
	stop := func() { cancel(); ln.Close(); wg.Wait() }
	_, backend, err := sqlite.New(ctx, &wg, &drivers.Config{CompactBatchSize: 1000, CompactMinRetain: 1000, CompactInterval: 5 * time.Minute, CompactTimeout: 30 * time.Second, PollBatchSize: 500, PollInterval: time.Second, DataSourceName: filepath.Join(dir, "state.db") + "?" + sqlite.DefaultParams})
	if err != nil {
		stop()
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := backend.Start(ctx); err != nil {
		stop()
		return nil, err
	}
	rpc := grpc.NewServer()
	server.New(backend, "http", 5*time.Second, "3.7.4").Register(rpc)
	wg.Go(func() { rpc.Serve(ln) })
	return &Store{"http://" + ln.Addr().String(), func() { rpc.Stop(); stop() }}, nil
}

// Connect leaves lifecycle ownership with the operator for external stores.
func Connect(ctx context.Context, dir, endpoint string) (*Store, error) {
	if endpoint == "" {
		return Open(ctx, dir)
	}
	return &Store{Endpoint: endpoint, close: func() {}}, nil
}

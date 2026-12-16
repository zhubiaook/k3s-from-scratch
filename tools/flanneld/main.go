package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/flannel-io/flannel/pkg/backend"
	_ "github.com/flannel-io/flannel/pkg/backend/vxlan"
	"github.com/flannel-io/flannel/pkg/ipmatch"
	"github.com/flannel-io/flannel/pkg/subnet/kube"
)

func main() {
	if len(os.Args) != 5 {
		log.Fatal("expected node name, kubeconfig, network file and lease file")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := os.Setenv("NODE_NAME", os.Args[1]); err != nil {
		log.Fatal(err)
	}
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	sm, err := kube.NewSubnetManager(ctx, "", os.Args[2], "flannel.alpha.coreos.com", os.Args[3], false)
	if err != nil {
		return err
	}
	cfg, err := sm.GetNetworkConfig(ctx)
	if err != nil {
		return err
	}
	stack, err := ipmatch.GetIPFamily(true, false)
	if err != nil {
		return err
	}
	iface, err := ipmatch.LookupExtIface(os.Getenv("K3S_FLANNEL_IFACE"), "", "", stack, ipmatch.PublicIPOpts{})
	if err != nil {
		return err
	}
	manager := backend.NewManager(ctx, sm, iface)
	driver, err := manager.GetBackend(cfg.BackendType)
	if err != nil {
		return err
	}
	var wg sync.WaitGroup
	// Kubelet health may precede the Node controller's PodCIDR assignment.
	for {
		network, err := driver.RegisterNetwork(ctx, &wg, cfg)
		if err == nil {
			lease := network.Lease()
			if err := sm.HandleSubnetFile(os.Args[4], cfg, false, lease.Subnet, lease.IPv6Subnet, network.MTU()); err != nil {
				return err
			}
			network.Run(ctx)
			wg.Wait()
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Second):
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

package agent

import (
	"context"
	"io"

	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/config"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/executor"
	"github.com/zhubiaook/k3s-from-scratch/pkg/signals"
)

func getNodeConfig(envInfo *cmds.Agent) *config.Node {
	return &config.Node{
		ServerURL: envInfo.ServerURL,
	}
}

func Run(ctx context.Context, w io.Writer, cfg *cmds.Agent) error {
	nodeConfig := getNodeConfig(cfg)

	if err := executor.Bootstrap(ctx, nodeConfig); err != nil {
		return err
	}

	go func() {
		if err := executor.Containerd(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.KubeProxy(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.Kubelet(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	return nil
}

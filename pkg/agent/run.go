package agent

import (
	"context"
	"fmt"
	"io"

	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/executor"
)

func components() []string {
	return []string{
		"node=kubelet",
		"node=containerd",
		"node=kube-proxy",
		"node=flannel",
	}
}

func Run(ctx context.Context, w io.Writer, cfg *cmds.Agent) error {
	fmt.Printf("AgentConfig: %#v\n", cfg)
	return executor.Run(ctx, w, components())
}

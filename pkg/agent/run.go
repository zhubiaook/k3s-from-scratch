package agent

import (
	"context"
	"io"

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

func Run(ctx context.Context, w io.Writer) error {
	return executor.Run(ctx, w, components())
}

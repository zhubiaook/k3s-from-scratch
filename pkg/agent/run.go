package agent

import (
	"context"
	"io"

	"k3s-from-scratch/pkg/daemons/executor"
)

func Components() []string                       { return []string{"node=containerd", "node=kubelet", "node=kube-proxy"} }
func Run(ctx context.Context, w io.Writer) error { return executor.Run(ctx, w, Components()) }

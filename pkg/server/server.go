package server

import (
	"context"
	"io"

	"k3s-from-scratch/pkg/agent"
	"k3s-from-scratch/pkg/daemons/control"
	"k3s-from-scratch/pkg/daemons/executor"
)

// StartServer includes a local worker so a single host can run workloads.
func StartServer(ctx context.Context, w io.Writer) error {
	return executor.Run(ctx, w, append(control.Components(), agent.Components()...))
}

package server

import (
	"context"
	"fmt"
	"io"

	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/executor"
)

func components() []string {
	return []string{
		"control=kube-apiserver",
		"control=kube-scheduler",
		"control=kube-controller-manager",
		"control=datastore",
	}
}

func StartServer(ctx context.Context, w io.Writer, cfg *cmds.Server) error {
	fmt.Printf("ServerConfig: %#v\n", cfg)
	return executor.Run(ctx, w, components())
}

package server

import (
	"context"
	"io"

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

func StartServer(ctx context.Context, w io.Writer) error {
	return executor.Run(ctx, w, components())
}

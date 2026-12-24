package server

import (
	"context"
	"io"

	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/control"
)

func PrepareServer(ctx context.Context) error {
	return control.Prepare(ctx)
}

func StartServer(ctx context.Context, w io.Writer, cfg *cmds.Server) error {
	return control.Server(ctx)
}

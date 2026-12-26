package server

import (
	"context"
	"sync"

	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/config"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/control"
)

func PrepareServer(ctx context.Context, wg *sync.WaitGroup) error {
	controlConfig := &config.Control{
		BindAddress: cmds.AgentConfig.BindAddress,
		HTTPSPort:   cmds.ServerConfig.HTTPSPort,
		Runtime:     &config.ControlRuntime{},
	}
	return control.Prepare(ctx, wg, controlConfig)
}

func StartServer(ctx context.Context, cfg *cmds.Server) error {
	return control.Server(ctx)
}

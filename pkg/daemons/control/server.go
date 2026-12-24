package control

import (
	"context"

	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/executor"
	"github.com/zhubiaook/k3s-from-scratch/pkg/signals"
)

func Server(ctx context.Context) error {
	go func() {
		if err := executor.ETCD(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.APIServer(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.ControllerManager(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.Scheduler(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	return nil
}

func Prepare(ctx context.Context) error {
	return nil
}

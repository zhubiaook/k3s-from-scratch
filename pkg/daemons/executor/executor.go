package executor

import (
	"context"
	"errors"

	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/config"
)

var (
	executor          Executor
	ErrNotInitialized = errors.New("executor not initialized")
)

type Executor interface {
	Bootstrap(context.Context, *config.Node)
	Kubelet(context.Context)
	KubeProxy(context.Context)
	Containerd(context.Context)

	APIServer(context.Context)
	Scheduler(context.Context)
	ControllerManager(context.Context)
	ETCD(context.Context)

	ETCDReadyChan() <-chan struct{}
	NodeReadyChan() <-chan struct{}
	APIServerReadyChan() <-chan struct{}
	CRIReadyChan() <-chan struct{}
}

func Set(driver Executor) {
	executor = driver
}

func Bootstrap(ctx context.Context, cfg *config.Node) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.Bootstrap(ctx, cfg)
	return nil
}

func Kubelet(ctx context.Context) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.Kubelet(ctx)
	return nil
}

func KubeProxy(ctx context.Context) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.KubeProxy(ctx)
	return nil
}

func Containerd(ctx context.Context) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.Containerd(ctx)
	return nil
}

func APIServer(ctx context.Context) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.APIServer(ctx)
	return nil
}

func Scheduler(ctx context.Context) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.Scheduler(ctx)
	return nil
}

func ControllerManager(ctx context.Context) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.ControllerManager(ctx)
	return nil
}

func ETCD(ctx context.Context) error {
	if executor == nil {
		return ErrNotInitialized
	}

	executor.ETCD(ctx)
	return nil
}

func ETCDReadyChan() <-chan struct{} {
	if executor == nil {
		return nil
	}

	return executor.ETCDReadyChan()
}

func NodeReadyChan() <-chan struct{} {
	if executor == nil {
		return nil
	}

	return executor.NodeReadyChan()
}

func APIServerReadyChan() <-chan struct{} {
	if executor == nil {
		return nil
	}

	return executor.APIServerReadyChan()
}

func CRIReadyChan() <-chan struct{} {
	if executor == nil {
		return nil
	}

	return executor.CRIReadyChan()
}

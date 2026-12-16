package embed

import (
	"context"
	"fmt"
	"k3s-from-scratch/pkg/agent/netpol"
	"k3s-from-scratch/pkg/cloudprovider"
	"k3s-from-scratch/pkg/deploy"
	"time"

	"github.com/spf13/cobra"
	logs "k8s.io/component-base/logs/api/v1"
	api "k8s.io/kubernetes/cmd/kube-apiserver/app"
	controllers "k8s.io/kubernetes/cmd/kube-controller-manager/app"
	proxy "k8s.io/kubernetes/cmd/kube-proxy/app"
	scheduler "k8s.io/kubernetes/cmd/kube-scheduler/app"
	kubelet "k8s.io/kubernetes/cmd/kubelet/app"

	"k3s-from-scratch/pkg/daemons/executor"
)

type Embedded struct{ *executor.Process }

func New(p *executor.Process) executor.Executor {
	logs.ReapplyHandling = logs.ReapplyHandlingIgnoreUnchanged
	return &Embedded{p}
}

func (e *Embedded) Run(ctx context.Context, name string, ready func()) error {
	spec := e.Commands[name]
	var cmd *cobra.Command
	switch spec.Binary {
	case "ccm":
		defer e.Log("stopped", name)
		return cloudprovider.Run(ctx, spec.Args[0], func() { e.Log("ready", name); ready() })
	case "deploy":
		defer e.Log("stopped", name)
		return deploy.Run(ctx, spec.Args[0], func() { e.Log("ready", name); ready() })
	case "netpol":
		defer e.Log("stopped", name)
		return netpol.Run(ctx, spec.Args[0], func() { e.Log("ready", name); ready() })
	case "kube-apiserver":
		cmd = api.NewAPIServerCommand(ctx.Done())
	case "kube-controller-manager":
		cmd = controllers.NewControllerManagerCommand()
	case "kube-scheduler":
		cmd = scheduler.NewSchedulerCommand(ctx.Done())
	case "kubelet":
		cmd = kubelet.NewKubeletCommand(ctx)
	case "kube-proxy":
		cmd = proxy.NewProxyCommand()
	default:
		return e.Process.Run(ctx, name, ready)
	}
	cmd.SetArgs(spec.Args)
	done := make(chan error, 1)
	go func() { done <- cmd.ExecuteContext(ctx) }()
	deadline, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	var last error
	for {
		select {
		case err := <-done:
			return fmt.Errorf("%s exited during startup: %v", name, err)
		case <-deadline.Done():
			return fmt.Errorf("%s readiness: %w (last probe: %v)", name, deadline.Err(), last)
		case <-tick.C:
			if last = spec.Probe(deadline); last != nil {
				continue
			}
			if err := e.Log("embedded", name); err != nil {
				return err
			}
			if err := e.Log("ready", name); err != nil {
				return err
			}
			ready()
			defer e.Log("stopped", name)
			select {
			case err := <-done:
				return err
			case <-ctx.Done():
				// Some Kubernetes commands own process-wide workers that outlive cancellation.
				select {
				case <-done:
				case <-time.After(5 * time.Second):
				}
				return nil
			}
		}
	}
}

package agent

import (
	"k3s-from-scratch/pkg/agent/containerd"
	"k3s-from-scratch/pkg/agent/flannel"
	"k3s-from-scratch/pkg/configfilearg"
	node "k3s-from-scratch/pkg/daemons/agent"
	"k3s-from-scratch/pkg/daemons/executor"
	"path/filepath"
)

func Configure(cfg configfilearg.Config, runner *executor.Process) error {
	overlay, err := flannel.Command(cfg.DataDir, cfg.NodeName)
	if err != nil {
		return err
	}
	runner.Commands["node=flannel"] = overlay
	runtime, err := containerd.Command(cfg.DataDir)
	if err != nil {
		return err
	}
	runner.Commands["node=containerd"] = runtime
	kubelet, err := node.Kubelet(cfg.DataDir, cfg.NodeName, cfg.NodeIP)
	if err != nil {
		return err
	}
	runner.Commands["node=kubelet"] = kubelet
	proxy, err := node.Proxy(cfg.DataDir, cfg.NodeName)
	if err != nil {
		return err
	}
	runner.Commands["node=kube-proxy"] = proxy
	runner.Commands["node=netpol"] = executor.Command{Binary: "netpol", Args: []string{filepath.Join(cfg.DataDir, "flannel.kubeconfig")}}
	return nil
}

func Components() []string {
	return []string{"node=containerd", "node=kubelet", "node=flannel", "node=kube-proxy", "node=netpol"}
}

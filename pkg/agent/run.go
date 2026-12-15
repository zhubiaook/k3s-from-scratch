package agent

func Components() []string {
	return []string{"node=containerd", "node=kubelet", "node=flannel", "node=kube-proxy"}
}

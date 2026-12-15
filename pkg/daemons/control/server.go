package control

func Components() []string {
	return []string{"control=datastore", "control=kube-apiserver", "control=kube-controller-manager", "control=kube-scheduler"}
}

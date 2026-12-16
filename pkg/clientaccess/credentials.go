package clientaccess

import (
	"fmt"
	"net"
	"path/filepath"

	"k3s-from-scratch/pkg/bootstrap"
	"k3s-from-scratch/pkg/daemons/control/deps"
)

type Credentials struct {
	CA, Cert, Key, Kubelet, Proxy, Flannel []byte
}
type Registration struct {
	State       bootstrap.State
	Credentials Credentials
}

// Issue provides client identities and a serving key without exporting the CA key.
func Issue(ca *deps.Authority, name, ip, api string) (Credentials, error) {
	if ip == "" {
		ip = "127.0.0.1"
	}
	if net.ParseIP(ip) == nil || ca == nil {
		return Credentials{}, fmt.Errorf("invalid node address or authority")
	}
	c := Credentials{CA: ca.PEM}
	var err error
	c.Cert, c.Key, err = ca.Server(name, name, ip, "127.0.0.1")
	if err != nil {
		return c, err
	}
	c.Kubelet, err = ConfigBytes(api, "system:node:"+name, ca, "system:nodes")
	if err != nil {
		return c, err
	}
	c.Proxy, err = ConfigBytes(api, "system:kube-proxy", ca, "system:node-proxier")
	if err != nil {
		return c, err
	}
	c.Flannel, err = ConfigBytes(api, "course-flannel", ca)
	return c, err
}

func (c Credentials) Save(dir string) error {
	files := map[string][]byte{"tls/ca.crt": c.CA, "tls/node.crt": c.Cert, "tls/node.key": c.Key, "kubelet.kubeconfig": c.Kubelet, "proxy.kubeconfig": c.Proxy, "flannel.kubeconfig": c.Flannel}
	for path, raw := range files {
		if len(raw) == 0 {
			return fmt.Errorf("missing %s", path)
		}
		if err := deps.WriteFile(filepath.Join(dir, path), raw); err != nil {
			return err
		}
	}
	return nil
}

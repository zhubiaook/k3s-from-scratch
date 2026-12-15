package agent

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"k3s-from-scratch/pkg/agent/containerd"
	"k3s-from-scratch/pkg/clientaccess"
	"k3s-from-scratch/pkg/daemons/control"
	"k3s-from-scratch/pkg/daemons/control/deps"
	"k3s-from-scratch/pkg/daemons/executor"
)

func Kubelet(root, name string, ca *deps.Authority) (executor.Command, error) {
	dir, err := filepath.Abs(root)
	if err != nil {
		return executor.Command{}, err
	}
	config := filepath.Join(dir, "kubelet.kubeconfig")
	if err := clientaccess.WriteConfig(config, control.APIURL, "system:node:"+name, ca, "system:nodes"); err != nil {
		return executor.Command{}, err
	}
	settings := filepath.Join(dir, "kubelet.yaml")
	raw := fmt.Sprintf(`apiVersion: kubelet.config.k8s.io/v1beta1
kind: KubeletConfiguration
cgroupDriver: systemd
failSwapOn: false
containerRuntimeEndpoint: %q
authentication:
  anonymous:
    enabled: false
  webhook:
    enabled: true
  x509:
    clientCAFile: %q
authorization:
  mode: Webhook
clusterDomain: cluster.local
clusterDNS: ["10.43.0.10"]
healthzBindAddress: 127.0.0.1
address: 127.0.0.1
resolvConf: /etc/resolv.conf
`, "unix://"+containerd.Socket(dir), filepath.Join(dir, "tls", "ca.crt"))
	if err := deps.WriteFile(settings, []byte(raw)); err != nil {
		return executor.Command{}, err
	}
	return executor.Command{Binary: "kubelet", Args: []string{
		"--config=" + settings, "--kubeconfig=" + config, "--hostname-override=" + name,
		"--root-dir=" + filepath.Join(dir, "kubelet"), "--cert-dir=" + filepath.Join(dir, "tls", "kubelet"),
		"--volume-plugin-dir=" + filepath.Join(dir, "flexvolume"),
	}, Probe: localHealth("http://127.0.0.1:10248/healthz")}, nil
}

func localHealth(url string) func(context.Context) error {
	return func(ctx context.Context) error {
		client := http.Client{Timeout: time.Second}
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return fmt.Errorf("%s: %s", url, resp.Status)
		}
		return nil
	}
}

func Proxy(dir, name string, ca *deps.Authority) (executor.Command, error) {
	config := filepath.Join(dir, "proxy.kubeconfig")
	if err := clientaccess.WriteConfig(config, control.APIURL, "system:kube-proxy", ca, "system:node-proxier"); err != nil {
		return executor.Command{}, err
	}
	return executor.Command{Binary: "kube-proxy", Args: []string{
		"--kubeconfig=" + config, "--hostname-override=" + name, "--cluster-cidr=10.42.0.0/16",
		"--proxy-mode=iptables", "--healthz-bind-address=127.0.0.1:10256",
		"--conntrack-max-per-core=0", "--conntrack-tcp-timeout-established=0s", "--conntrack-tcp-timeout-close-wait=0s",
		"--iptables-localhost-nodeports=false",
	}, Probe: localHealth("http://127.0.0.1:10256/healthz")}, nil
}

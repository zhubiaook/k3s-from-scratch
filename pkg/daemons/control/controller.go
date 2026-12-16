package control

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"k3s-from-scratch/pkg/clientaccess"
	"k3s-from-scratch/pkg/daemons/control/deps"
	"k3s-from-scratch/pkg/daemons/executor"
)

func Component(dir, name, port, ip string, ca *deps.Authority, elect bool) (executor.Command, error) {
	config := filepath.Join(dir, name+".kubeconfig")
	if err := clientaccess.WriteConfig(config, APIURL(ip), "system:"+name, ca); err != nil {
		return executor.Command{}, err
	}
	base := filepath.Join(dir, "tls")
	args := []string{
		"--kubeconfig=" + config, "--authentication-kubeconfig=" + config, "--authorization-kubeconfig=" + config,
		fmt.Sprintf("--leader-elect=%t", elect), "--bind-address=127.0.0.1", "--secure-port=" + port,
		"--tls-cert-file=" + filepath.Join(base, "api.crt"), "--tls-private-key-file=" + filepath.Join(base, "api.key"),
	}
	if name == "kube-controller-manager" {
		args = append(args, "--flex-volume-plugin-dir="+filepath.Join(dir, "flexvolume"), "--root-ca-file="+filepath.Join(base, "ca.crt"),
			"--cluster-signing-cert-file="+filepath.Join(base, "ca.crt"),
			"--cluster-signing-key-file="+filepath.Join(base, "ca.key"),
			"--service-account-private-key-file="+filepath.Join(base, "service.key"),
			"--use-service-account-credentials=true", "--allocate-node-cidrs=true", "--cluster-cidr=10.42.0.0/16", "--service-cluster-ip-range=10.43.0.0/16")
	}
	return executor.Command{Binary: name, Args: args, Probe: health(ca, "https://127.0.0.1:"+port+"/healthz")}, nil
}

func health(ca *deps.Authority, url string) func(context.Context) error {
	roots := x509.NewCertPool()
	roots.AddCert(ca.Cert)
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{RootCAs: roots}}}
	return func(ctx context.Context) error {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: %s", url, resp.Status)
		}
		return nil
	}
}

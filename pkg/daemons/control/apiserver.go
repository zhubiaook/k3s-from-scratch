package control

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"k3s-from-scratch/pkg/daemons/control/deps"
	"k3s-from-scratch/pkg/daemons/executor"
)

const APIURL = "https://127.0.0.1:6444"

func APIServer(dir, endpoint string, ca *deps.Authority) (executor.Command, error) {
	tlsDir := filepath.Join(dir, "tls")
	cert, key, err := ca.Server("kube-apiserver", "127.0.0.1", "localhost", "10.43.0.1", "kubernetes", "kubernetes.default", "kubernetes.default.svc", "kubernetes.default.svc.cluster.local")
	if err != nil {
		return executor.Command{}, err
	}
	for file, data := range map[string][]byte{"api.crt": cert, "api.key": key} {
		if err := deps.WriteFile(filepath.Join(tlsDir, file), data); err != nil {
			return executor.Command{}, err
		}
	}
	// Preserve the token signing key independently of serving certificate renewal.
	sa := filepath.Join(tlsDir, "service.key")
	if _, err := os.Stat(sa); os.IsNotExist(err) {
		_, signingKey, err := ca.Server("service-account")
		if err != nil {
			return executor.Command{}, err
		}
		if err := deps.WriteFile(sa, signingKey); err != nil {
			return executor.Command{}, err
		}
	} else if err != nil {
		return executor.Command{}, err
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca.Cert)
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{RootCAs: roots}}}
	return executor.Command{Binary: "kube-apiserver", Args: []string{
		"--cert-dir=" + tlsDir, "--bind-address=127.0.0.1", "--advertise-address=127.0.0.1", "--endpoint-reconciler-type=none", "--secure-port=6444",
		"--etcd-servers=" + endpoint, "--service-cluster-ip-range=10.43.0.0/16",
		"--authorization-mode=Node,RBAC", "--client-ca-file=" + filepath.Join(tlsDir, "ca.crt"),
		"--tls-cert-file=" + filepath.Join(tlsDir, "api.crt"), "--tls-private-key-file=" + filepath.Join(tlsDir, "api.key"),
		"--service-account-issuer=https://kubernetes.default.svc.cluster.local",
		"--service-account-key-file=" + sa, "--service-account-signing-key-file=" + sa,
	}, Probe: func(ctx context.Context) error {
		req, err := http.NewRequestWithContext(ctx, "GET", APIURL+"/readyz", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("API readiness: %s", resp.Status)
		}
		return nil
	}}, nil
}

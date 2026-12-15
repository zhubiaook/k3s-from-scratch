package control

import (
	"os"
	"path/filepath"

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
	proxyDir := filepath.Join(tlsDir, "proxy")
	proxyCA, err := deps.LoadCA(proxyDir)
	if err != nil {
		return executor.Command{}, err
	}
	proxyCert, proxyKey, err := proxyCA.Client("front-proxy-client")
	if err != nil {
		return executor.Command{}, err
	}
	for file, data := range map[string][]byte{"api.crt": cert, "api.key": key, "proxy.crt": proxyCert, "proxy.key": proxyKey} {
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
	return executor.Command{Binary: "kube-apiserver", Args: []string{
		"--cert-dir=" + tlsDir, "--bind-address=127.0.0.1", "--advertise-address=127.0.0.1", "--endpoint-reconciler-type=none", "--secure-port=6444",
		"--etcd-servers=" + endpoint, "--service-cluster-ip-range=10.43.0.0/16",
		"--requestheader-client-ca-file=" + filepath.Join(proxyDir, "ca.crt"),
		"--requestheader-allowed-names=front-proxy-client",
		"--requestheader-username-headers=X-Remote-User", "--requestheader-group-headers=X-Remote-Group", "--requestheader-extra-headers-prefix=X-Remote-Extra-",
		"--proxy-client-cert-file=" + filepath.Join(tlsDir, "proxy.crt"), "--proxy-client-key-file=" + filepath.Join(tlsDir, "proxy.key"),
		"--authorization-mode=Node,RBAC", "--client-ca-file=" + filepath.Join(tlsDir, "ca.crt"),
		"--tls-cert-file=" + filepath.Join(tlsDir, "api.crt"), "--tls-private-key-file=" + filepath.Join(tlsDir, "api.key"),
		"--service-account-issuer=https://kubernetes.default.svc.cluster.local",
		"--service-account-key-file=" + sa, "--service-account-signing-key-file=" + sa,
	}, Probe: health(ca, APIURL+"/readyz")}, nil
}

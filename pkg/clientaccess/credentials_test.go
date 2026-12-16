package clientaccess

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"k3s-from-scratch/pkg/daemons/control/deps"
)

func TestWorkerIdentity(t *testing.T) {
	ca, err := deps.LoadCA(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Issue(ca, "blue", "bad", "https://localhost"); err == nil {
		t.Fatal("accepted invalid IP")
	}
	c, err := Issue(ca, "blue", "172.27.222.2", "https://172.27.222.1:6444")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err = c.Save(dir); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"kubelet.kubeconfig", "proxy.kubeconfig", "flannel.kubeconfig"} {
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || bytes.Contains(b, []byte("admin")) || !bytes.Contains(b, []byte("172.27.222.1:6444")) {
			t.Fatalf("unexpected worker config %s: %v", file, err)
		}
	}
	if _, err = os.Stat(filepath.Join(dir, "tls/ca.key")); !os.IsNotExist(err) {
		t.Fatal("worker received CA key")
	}
}

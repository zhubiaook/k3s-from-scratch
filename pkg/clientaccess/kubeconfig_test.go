package clientaccess

import (
	"k3s-from-scratch/pkg/daemons/control/deps"
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateConfig(t *testing.T) {
	dir := t.TempDir()
	ca, err := deps.LoadCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "admin.kubeconfig")
	if err := WriteConfig(path, "https://localhost:6444", "lab-admin", ca, "system:masters"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatal(info.Mode())
	}
}

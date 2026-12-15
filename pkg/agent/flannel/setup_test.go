package flannel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLeaseRange(t *testing.T) {
	dir := t.TempDir()
	if err := WriteBridge(dir, "10.42.7.0/24"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "cni", "10-course.conflist"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Plugins []struct {
			IPAM struct{ Subnet, DataDir string }
		}
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	ipam := config.Plugins[0].IPAM
	if ipam.Subnet != "10.42.7.0/24" || ipam.DataDir != filepath.Join(dir, "leases") {
		t.Fatal(ipam)
	}
}

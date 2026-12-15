package flannel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLeaseRange(t *testing.T) {
	dir := t.TempDir()
	if err := WriteBridge(dir, "10.42.7.0/24", 1450); err != nil {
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

func TestFlannelLease(t *testing.T) {
	subnet, mtu, err := parseLease("FLANNEL_SUBNET=10.42.2.1/24\nFLANNEL_MTU=1450\n")
	if err != nil || subnet != "10.42.2.0/24" || mtu != 1450 {
		t.Fatal(subnet, mtu, err)
	}
	if _, _, err := parseLease(""); err == nil {
		t.Fatal("missing lease accepted")
	}
}

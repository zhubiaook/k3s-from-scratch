package flannel

import (
	"encoding/json"
	"path/filepath"

	"k3s-from-scratch/pkg/daemons/control/deps"
)

// WriteBridge delegates address allocation to host-local. Keep its leases
// under this lab's data directory so separate runs do not share allocations.
func WriteBridge(dir, subnet string, mtu int) error {
	base, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	type object = map[string]any
	config := object{
		"cniVersion": "1.0.0", "name": "k3s-course", "plugins": []object{
			{"type": "bridge", "bridge": "course0", "mtu": mtu, "isGateway": true, "hairpinMode": true,
				"ipam": object{"type": "host-local", "subnet": subnet, "dataDir": filepath.Join(base, "leases"),
					"routes": []object{{"dst": "0.0.0.0/0"}}}},
			{"type": "portmap", "capabilities": object{"portMappings": true}},
		},
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return deps.WriteFile(filepath.Join(base, "cni", "10-course.conflist"), data)
}

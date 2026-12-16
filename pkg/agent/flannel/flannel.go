package flannel

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"k3s-from-scratch/pkg/daemons/control/deps"
	"k3s-from-scratch/pkg/daemons/executor"
)

func Command(dir, node string) (executor.Command, error) {
	config := filepath.Join(dir, "network.json")
	lease := filepath.Join(dir, "subnet.env")
	if err := os.Remove(lease); err != nil && !os.IsNotExist(err) {
		return executor.Command{}, err
	}
	if err := deps.WriteFile(config, []byte(`{"Network":"10.42.0.0/16","Backend":{"Type":"vxlan"}}`)); err != nil {
		return executor.Command{}, err
	}
	return executor.Command{
		Binary: "flanneld", Args: []string{node, filepath.Join(dir, "flannel.kubeconfig"), config, lease},
		Probe: func(context.Context) error {
			raw, err := os.ReadFile(lease)
			if err != nil {
				return err
			}
			subnet, mtu, err := parseLease(string(raw))
			if err != nil {
				return err
			}
			return WriteBridge(dir, subnet, mtu)
		},
	}, nil
}

func parseLease(raw string) (string, int, error) {
	fields := map[string]string{}
	for _, line := range strings.Fields(raw) {
		k, v, _ := strings.Cut(line, "=")
		fields[k] = v
	}
	prefix, err := netip.ParsePrefix(fields["FLANNEL_SUBNET"])
	if err != nil {
		return "", 0, err
	}
	mtu, err := strconv.Atoi(fields["FLANNEL_MTU"])
	if err != nil || mtu < 576 || mtu > 65535 {
		return "", 0, fmt.Errorf("invalid flannel MTU")
	}
	return prefix.Masked().String(), mtu, nil
}

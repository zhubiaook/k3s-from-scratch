package server

import (
	"fmt"
	"net"
	"path/filepath"

	"k3s-from-scratch/pkg/bootstrap"
	"k3s-from-scratch/pkg/clientaccess"
	"k3s-from-scratch/pkg/configfilearg"
	"k3s-from-scratch/pkg/daemons/control"
	"k3s-from-scratch/pkg/daemons/control/deps"
)

// Prepare creates the private bootstrap material before starting any server.
func Prepare(cfg configfilearg.Config) error {
	if net.ParseIP(cfg.NodeIP) == nil {
		return fmt.Errorf("bootstrap requires --node-ip")
	}
	dir := cfg.DataDir
	ca, err := deps.LoadCA(filepath.Join(dir, "tls"))
	if err != nil {
		return err
	}
	if _, err := bootstrap.Load(dir, ca.PEM); err != nil {
		return err
	}
	if _, err := clientaccess.Secret(filepath.Join(dir, "token"), cfg.Token); err != nil {
		return err
	}
	if _, err := control.APIServer(dir, "", cfg.NodeIP, ca); err != nil {
		return err
	}
	db := filepath.Join(dir, "tls", "etcd")
	authority, err := deps.LoadCA(db)
	if err != nil {
		return err
	}
	cert, key, err := authority.Member(cfg.NodeName, cfg.NodeIP)
	if err != nil {
		return err
	}
	for name, raw := range map[string][]byte{"member.crt": cert, "member.key": key} {
		if err := deps.WriteFile(filepath.Join(db, name), raw); err != nil {
			return err
		}
	}
	return nil
}

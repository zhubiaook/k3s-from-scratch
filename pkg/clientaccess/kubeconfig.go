package clientaccess

import (
	"encoding/json"

	"k3s-from-scratch/pkg/daemons/control/deps"
)

// WriteConfig embeds public trust and client credentials so the file is portable.
func WriteConfig(path, endpoint, name string, ca *deps.Authority, groups ...string) error {
	data, err := ConfigBytes(endpoint, name, ca, groups...)
	if err != nil {
		return err
	}
	return deps.WriteFile(path, data)
}
func ConfigBytes(endpoint, name string, ca *deps.Authority, groups ...string) ([]byte, error) {
	cert, key, err := ca.Client(name, groups...)
	if err != nil {
		return nil, err
	}
	type object = map[string]any
	cfg := object{
		"apiVersion": "v1", "kind": "Config", "current-context": "lab",
		"clusters": []object{{"name": "lab", "cluster": object{"server": endpoint, "certificate-authority-data": ca.PEM}}},
		"users":    []object{{"name": name, "user": object{"client-certificate-data": cert, "client-key-data": key}}},
		"contexts": []object{{"name": "lab", "context": object{"cluster": "lab", "user": name}}},
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}
	return data, nil
}

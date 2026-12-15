package bootstrap

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"k3s-from-scratch/pkg/daemons/control/deps"
)

type State struct {
	ID          string `json:"clusterID"`
	CAHash      string `json:"caHash"`
	ClusterCIDR string `json:"clusterCIDR"`
	ServiceCIDR string `json:"serviceCIDR"`
}

func Load(dir string, ca []byte) (State, error) {
	path := filepath.Join(dir, "bootstrap.json")
	hash := fmt.Sprintf("%x", sha256.Sum256(ca))
	var s State
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		s = State{rand.Text(), hash, "10.42.0.0/16", "10.43.0.0/16"}
		raw, err = json.Marshal(s)
		if err != nil {
			return s, err
		}
		return s, deps.WriteFile(path, raw)
	}
	if err != nil {
		return s, err
	}
	if err = json.Unmarshal(raw, &s); err != nil {
		return s, err
	}
	if s.ID == "" || s.CAHash != hash || s.ClusterCIDR == "" || s.ServiceCIDR == "" {
		return s, fmt.Errorf("invalid bootstrap state or CA mismatch")
	}
	return s, nil
}

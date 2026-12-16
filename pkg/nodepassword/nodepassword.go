package nodepassword

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"k3s-from-scratch/pkg/daemons/control/deps"
)

var valid = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

type Registry struct {
	Dir string
	mu  sync.Mutex
}

// Ensure binds the first random credential to the node name.
func (r *Registry) Ensure(name, password string) error {
	return r.verify(name, password, true)
}
func (r *Registry) Check(name, password string) error { return r.verify(name, password, false) }
func (r *Registry) verify(name, password string, create bool) error {
	if !valid.MatchString(name) || len(password) < 20 {
		return fmt.Errorf("invalid node identity")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	path := filepath.Join(r.Dir, name)
	sum := sha256.Sum256([]byte(password))
	saved, err := os.ReadFile(path)
	if create && errors.Is(err, os.ErrNotExist) {
		return deps.WriteFile(path, sum[:])
	}
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(saved, sum[:]) != 1 {
		return fmt.Errorf("node identity conflict")
	}
	return nil
}

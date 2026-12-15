//go:build !linux

package embed

import "k3s-from-scratch/pkg/daemons/executor"

// Keep native CLI and configuration tests available on development hosts.
func New(p *executor.Process) executor.Executor { return p }

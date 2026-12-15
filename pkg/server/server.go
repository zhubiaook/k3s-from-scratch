package server

import (
	"io"

	"k3s-from-scratch/pkg/agent"
	"k3s-from-scratch/pkg/daemons/control"
)

// StartServer includes a local worker so a single host can run workloads.
func StartServer(w io.Writer) error {
	if err := control.Server(w); err != nil {
		return err
	}
	return agent.Run(w)
}

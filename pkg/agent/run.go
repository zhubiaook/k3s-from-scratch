package agent

import (
	"fmt"
	"io"
)

func Run(w io.Writer) error {
	components := []string{"kubelet", "containerd", "kube-proxy", "flannel"}
	for _, c := range components {
		if _, err := fmt.Fprintf(w, "mok node=%s\n", c); err != nil {
			return err
		}
	}
	return nil
}

package agent

import (
	"fmt"
	"io"
)

func Run(w io.Writer) error {
	for _, component := range []string{"containerd", "kubelet", "kube-proxy"} {
		if _, err := fmt.Fprintf(w, "mock node=%s\n", component); err != nil {
			return err
		}
	}
	return nil
}

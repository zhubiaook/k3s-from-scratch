package server

import (
	"fmt"
	"io"
)

func StartServer(w io.Writer) error {
	components := []string{"kube-apiserver", "kube-controller-manager", "kube-scheduler", "datastore"}
	for _, c := range components {
		if _, err := fmt.Fprintf(w, "mok control=%s\n", c); err != nil {
			return err
		}
	}
	return nil
}

package control

import (
	"fmt"
	"io"
)

func Server(w io.Writer) error {
	for _, component := range []string{"datastore", "kube-apiserver", "kube-controller-manager", "kube-scheduler"} {
		if _, err := fmt.Fprintf(w, "mock control=%s\n", component); err != nil {
			return err
		}
	}
	return nil
}

package server

import (
	"bytes"
	"strings"
	"testing"
)

func TestDefaultServer(t *testing.T) {
	var out bytes.Buffer
	if err := StartServer(&out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"kube-apiserver", "kubelet"} {
		if strings.Count(out.String(), name) != 1 {
			t.Fatalf("expected exactly one %s in %s", name, out.String())
		}
	}
}

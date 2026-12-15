package server

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestDefaultServer(t *testing.T) {
	var out bytes.Buffer
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := StartServer(ctx, &out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"kube-apiserver", "kubelet"} {
		if strings.Count(out.String(), name) != 2 {
			t.Fatalf("expected a start and stop for %s in %s", name, out.String())
		}
	}
}

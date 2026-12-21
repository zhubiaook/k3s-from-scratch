package server

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/zhubiaook/k3s-from-scratch/pkg/cli/cmds"
)

func TestDefaultServer(t *testing.T) {
	var out bytes.Buffer
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := StartServer(ctx, &out, &cmds.Server{}); err != nil {
		t.Errorf("%v", err)
	}

	for _, name := range []string{"kube-apiserver", "kube-scheduler"} {
		if strings.Count(out.String(), name) < 1 {
			t.Errorf("expected component '%s' in %s", name, out.String())
		}
	}
}

package server

import (
	"bytes"
	"strings"
	"testing"
)

func TestDefaultServer(t *testing.T) {
	var out bytes.Buffer
	if err := StartServer(&out); err != nil {
		t.Errorf("%v", err)
	}

	for _, name := range []string{"kube-apiserver", "kube-scheduler"} {
		if strings.Count(out.String(), name) != 1 {
			t.Errorf("expected component '%s' in %s", name, out.String())
		}
	}
}

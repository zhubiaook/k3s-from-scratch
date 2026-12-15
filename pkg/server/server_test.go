package server

import (
	"io"
	"k3s-from-scratch/pkg/configfilearg"
	"net"
	"testing"
)

func TestBusyPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if err := StartServer(t.Context(), io.Discard, configfilearg.Config{Listen: ln.Addr().String(), DataDir: t.TempDir()}); err == nil {
		t.Fatal("second listener started")
	}
}

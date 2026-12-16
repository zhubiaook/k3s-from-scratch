package tunnel

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rancher/remotedialer"
)

// Run exposes just the agent identity endpoint on the reverse connection.
func Run(ctx context.Context, u *url.URL, headers http.Header, tlsConfig *tls.Config, name string) error {
	addr, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	service := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, name)
	})}
	go service.Serve(addr)
	defer service.Close()
	target := u.JoinPath("v1-k3s", "connect")
	target.Scheme = "wss"
	dialer := &websocket.Dialer{TLSClientConfig: tlsConfig, HandshakeTimeout: 10 * time.Second}
	allow := func(proto, address string) bool { return proto == "tcp" && address == "agent.local:8080" }
	local := func(ctx context.Context, network, address string) (net.Conn, error) {
		if !allow(network, address) {
			return nil, fmt.Errorf("unknown agent service")
		}
		return (&net.Dialer{}).DialContext(ctx, "tcp", addr.Addr().String())
	}
	return remotedialer.ConnectToProxyWithDialer(ctx, target.String(), headers, allow, dialer, local, nil)
}

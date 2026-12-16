package server

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rancher/remotedialer"
	"k3s-from-scratch/pkg/clientaccess"
	"k3s-from-scratch/pkg/nodepassword"
)

func reverseRoutes(mux *http.ServeMux, registry *nodepassword.Registry, token string) {
	hub := remotedialer.New(func(r *http.Request) (string, bool, error) {
		name := r.Header.Get("K3s-Node-Name")
		err := registry.Check(name, r.Header.Get("K3s-Node-Password"))
		return name, err == nil, nil
	}, remotedialer.DefaultErrorWriter)
	mux.HandleFunc("GET /v1-k3s/connect", clientaccess.Require(token, hub.ServeHTTP))
	mux.HandleFunc("GET /v1-k3s/nodes/{name}/ping", clientaccess.Require(token, func(w http.ResponseWriter, r *http.Request) {
		transport := &http.Transport{DialContext: hub.Dialer(r.PathValue("name")), DisableKeepAlives: true}
		client := http.Client{Timeout: 3 * time.Second, Transport: transport}
		req, err := http.NewRequestWithContext(r.Context(), "GET", "http://agent.local:8080/ping", nil)
		if err != nil {
			http.Error(w, "invalid request", 500)
			return
		}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "agent offline", 503)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			http.Error(w, fmt.Sprintf("agent returned %d", resp.StatusCode), 502)
			return
		}
		io.Copy(w, io.LimitReader(resp.Body, 256))
	}))
}

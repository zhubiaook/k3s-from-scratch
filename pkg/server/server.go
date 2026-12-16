package server

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"k3s-from-scratch/pkg/bootstrap"
	"k3s-from-scratch/pkg/clientaccess"
	"k3s-from-scratch/pkg/daemons/control/deps"
	"k3s-from-scratch/pkg/nodepassword"
	"net"
	"net/http"
	"path/filepath"
	"time"

	"k3s-from-scratch/pkg/agent"
	"k3s-from-scratch/pkg/agent/containerd"
	"k3s-from-scratch/pkg/agent/flannel"
	"k3s-from-scratch/pkg/cluster"
	"k3s-from-scratch/pkg/configfilearg"
	node "k3s-from-scratch/pkg/daemons/agent"
	"k3s-from-scratch/pkg/daemons/control"
	"k3s-from-scratch/pkg/daemons/executor"
	"k3s-from-scratch/pkg/executor/embed"
)

func routes(token string, state bootstrap.State, dir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "pong")
	})
	mux.HandleFunc("GET /v1-k3s/config", clientaccess.Require(token, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	}))
	registry := &nodepassword.Registry{Dir: filepath.Join(dir, "nodes")}
	mux.HandleFunc("POST /v1-k3s/register", clientaccess.Require(token, func(w http.ResponseWriter, r *http.Request) {
		if err := registry.Ensure(r.Header.Get("K3s-Node-Name"), r.Header.Get("K3s-Node-Password")); err != nil {
			http.Error(w, "node rejected", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	}))
	reverseRoutes(mux, registry, token)
	return mux
}

func StartServer(ctx context.Context, w io.Writer, cfg configfilearg.Config) error {
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer ln.Close()
	ca, err := deps.LoadCA(filepath.Join(cfg.DataDir, "tls"))
	if err != nil {
		return fmt.Errorf("load authority: %w", err)
	}
	host, _, err := net.SplitHostPort(cfg.Listen)
	if err != nil {
		return err
	}
	cert, key, err := ca.Server("supervisor", "localhost", "127.0.0.1", "::1", host, cfg.NodeName)
	if err != nil {
		return err
	}
	pair, err := tls.X509KeyPair(cert, key)
	if err != nil {
		return err
	}
	ln = tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12})
	if _, err := fmt.Fprintf(w, "supervisor=https://%s\n", ln.Addr()); err != nil {
		return err
	}
	token, err := clientaccess.Secret(filepath.Join(cfg.DataDir, "token"), cfg.Token)
	if err != nil {
		return err
	}
	state, err := bootstrap.Load(cfg.DataDir, ca.PEM)
	if err != nil {
		return err
	}
	store, err := cluster.Open(context.WithoutCancel(ctx), filepath.Join(cfg.DataDir, "db"))
	if err != nil {
		return err
	}
	defer store.Close()
	fmt.Fprintf(w, "datastore=%s\n", store.Endpoint)
	api, err := control.APIServer(cfg.DataDir, store.Endpoint, ca)
	if err != nil {
		return err
	}
	if err := clientaccess.WriteConfig(filepath.Join(cfg.DataDir, "admin.kubeconfig"), control.APIURL, "lab-admin", ca, "system:masters"); err != nil {
		return err
	}
	runner := &executor.Process{Writer: w, Commands: map[string]executor.Command{"control=kube-apiserver": api}}
	manager, err := control.Component(cfg.DataDir, "kube-controller-manager", "10257", ca)
	if err != nil {
		return err
	}
	runner.Commands["control=kube-controller-manager"] = manager
	scheduler, err := control.Component(cfg.DataDir, "kube-scheduler", "10259", ca)
	if err != nil {
		return err
	}
	runner.Commands["control=kube-scheduler"] = scheduler
	overlay, err := flannel.Command(cfg.DataDir, cfg.NodeName)
	if err != nil {
		return err
	}
	runner.Commands["node=flannel"] = overlay
	runtime, err := containerd.Command(cfg.DataDir)
	if err != nil {
		return err
	}
	runner.Commands["node=containerd"] = runtime
	kubelet, err := node.Kubelet(cfg.DataDir, cfg.NodeName, ca)
	if err != nil {
		return err
	}
	runner.Commands["node=kubelet"] = kubelet
	proxy, err := node.Proxy(cfg.DataDir, cfg.NodeName, ca)
	if err != nil {
		return err
	}
	runner.Commands["node=kube-proxy"] = proxy
	srv := &http.Server{Handler: routes(token, state, cfg.DataDir), ReadHeaderTimeout: 5 * time.Second}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if err == http.ErrServerClosed {
			err = nil
		}
		done <- err
		cancel()
	}()
	runErr := executor.Supervise(ctx, embed.New(runner), append(control.Components(), agent.Components()...))
	shutdown, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	if err := srv.Shutdown(shutdown); err != nil {
		srv.Close()
		return err
	}
	if err := <-done; err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	return runErr
}

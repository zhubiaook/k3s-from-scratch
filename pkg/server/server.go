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
	"k3s-from-scratch/pkg/etcd"
	"k3s-from-scratch/pkg/nodepassword"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"k3s-from-scratch/pkg/agent"

	"k3s-from-scratch/pkg/cluster"
	"k3s-from-scratch/pkg/configfilearg"
	"k3s-from-scratch/pkg/deploy"

	"k3s-from-scratch/pkg/daemons/control"
	"k3s-from-scratch/pkg/daemons/executor"
	"k3s-from-scratch/pkg/executor/embed"
)

func routes(token string, state bootstrap.State, dir string, ca *deps.Authority, ip string) http.Handler {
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
		name := r.Header.Get("K3s-Node-Name")
		creds, err := clientaccess.Issue(ca, name, r.Header.Get("K3s-Node-IP"), control.APIURL(ip))
		if err != nil {
			http.Error(w, "invalid node parameters", 400)
			return
		}
		json.NewEncoder(w).Encode(clientaccess.Registration{State: state, Credentials: creds})
	}))
	reverseRoutes(mux, registry, token)
	return mux
}

func StartServer(ctx context.Context, w io.Writer, cfg configfilearg.Config) error {
	if cfg.ServerRole == "init" {
		return Prepare(cfg)
	}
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
	if cfg.EtcdMembers != "" {
		if cfg.DatastoreEndpoint != "" {
			return fmt.Errorf("choose external or embedded datastore")
		}
		member, err := etcd.Start(ctx, cfg.DataDir, cfg.NodeName, cfg.NodeIP, cfg.EtcdMembers)
		if err != nil {
			return err
		}
		defer member.Close()
		cfg.DatastoreEndpoint = member.Endpoint
	}
	store, err := cluster.Connect(context.WithoutCancel(ctx), filepath.Join(cfg.DataDir, "db"), cfg.DatastoreEndpoint)
	if err != nil {
		return err
	}
	defer store.Close()
	fmt.Fprintf(w, "datastore=%s\n", store.Endpoint)
	api, err := control.APIServer(cfg.DataDir, store.Endpoint, cfg.NodeIP, ca)
	if err != nil {
		return err
	}
	if err := clientaccess.WriteConfig(filepath.Join(cfg.DataDir, "admin.kubeconfig"), control.APIURL(cfg.NodeIP), "lab-admin", ca, "system:masters"); err != nil {
		return err
	}
	if strings.HasPrefix(store.Endpoint, "https://") {
		db := filepath.Join(cfg.DataDir, "tls", "etcd")
		api.Args = append(api.Args, "--etcd-cafile="+filepath.Join(db, "ca.crt"), "--etcd-certfile="+filepath.Join(db, "member.crt"), "--etcd-keyfile="+filepath.Join(db, "member.key"))
	}
	path := filepath.Join(cfg.DataDir, "encryption.json")
	if _, err := os.Stat(path); err == nil {
		api.Args = append(api.Args, "--encryption-provider-config="+path)
	} else if !os.IsNotExist(err) {
		return err
	}
	probe := api.Probe
	api.Probe = func(ctx context.Context) error {
		if err := probe(ctx); err != nil {
			return err
		}
		return deploy.Apply(ctx, cfg.DataDir, deploy.NetworkRole)
	}
	runner := &executor.Process{Writer: w, Commands: map[string]executor.Command{"control=kube-apiserver": api}}
	manager, err := control.Component(cfg.DataDir, "kube-controller-manager", "10257", cfg.NodeIP, ca, cfg.DatastoreEndpoint != "")
	if err != nil {
		return err
	}
	runner.Commands["control=kube-controller-manager"] = manager
	scheduler, err := control.Component(cfg.DataDir, "kube-scheduler", "10259", cfg.NodeIP, ca, cfg.DatastoreEndpoint != "")
	if err != nil {
		return err
	}
	runner.Commands["control=kube-scheduler"] = scheduler
	components := control.Components()
	if cfg.ServerRole == "full" {
		credentials, err := clientaccess.Issue(ca, cfg.NodeName, cfg.NodeIP, control.APIURL(cfg.NodeIP))
		if err != nil {
			return err
		}
		if err := credentials.Save(cfg.DataDir); err != nil {
			return err
		}
		if err := agent.Configure(cfg, runner); err != nil {
			return err
		}
		components = append(components, agent.Components()...)
		components = append(components, "control=ccm", "control=deploy")
	}
	srv := &http.Server{Handler: routes(token, state, cfg.DataDir, ca, cfg.NodeIP), ReadHeaderTimeout: 5 * time.Second}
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
	runner.Commands["control=ccm"] = executor.Command{Binary: "ccm", Args: []string{filepath.Join(cfg.DataDir, "admin.kubeconfig")}}
	runner.Commands["control=deploy"] = executor.Command{Binary: "deploy", Args: []string{cfg.DataDir}}
	runErr := executor.Supervise(ctx, embed.New(runner), components)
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

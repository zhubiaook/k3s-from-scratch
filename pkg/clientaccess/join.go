package clientaccess

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"k3s-from-scratch/pkg/agent/loadbalancer"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"k3s-from-scratch/pkg/bootstrap"
	"k3s-from-scratch/pkg/configfilearg"
)

type Session struct {
	bootstrap.State
	Supervisor *url.URL
	Headers    http.Header
	TLS        *tls.Config
}

func Join(ctx context.Context, cfg configfilearg.Config) (Session, error) {
	var state Session
	pool, err := loadbalancer.New(cfg.Server)
	if err != nil || cfg.Token == "" {
		return state, fmt.Errorf("join requires HTTPS server and token")
	}
	raw, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return state, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(raw) {
		return state, fmt.Errorf("invalid CA")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
	defer transport.CloseIdleConnections()
	client := http.Client{Transport: transport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	u, err := pool.Select(ctx, &client)
	if err != nil {
		return state, err
	}
	password, err := Secret(filepath.Join(cfg.DataDir, "agent", "password"), "")
	if err != nil {
		return state, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", u.JoinPath("v1-k3s", "register").String(), nil)
	if err != nil {
		return state, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("K3s-Node-IP", cfg.NodeIP)
	req.Header.Set("K3s-Node-Name", cfg.NodeName)
	req.Header.Set("K3s-Node-Password", password)
	resp, err := client.Do(req)
	if err != nil {
		return state, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return state, fmt.Errorf("registration: %s", resp.Status)
	}
	var response Registration
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return state, err
	}
	state.State = response.State
	if err := response.Credentials.Save(cfg.DataDir); err != nil {
		return state, err
	}
	if state.ID == "" {
		return state, fmt.Errorf("empty cluster ID")
	}
	state.Supervisor = u
	state.Headers = req.Header
	state.TLS = transport.TLSClientConfig
	return state, nil
}

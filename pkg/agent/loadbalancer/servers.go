package loadbalancer

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
)

// Pool rotates the first candidate per request. Only a failed probe can
// trigger failover, so registration POSTs are never replayed implicitly.
type Pool struct {
	peers []*url.URL
	next  atomic.Uint64
}

func New(list string) (*Pool, error) {
	pool := &Pool{}
	for _, addr := range strings.Split(list, ",") {
		u, err := url.Parse(strings.TrimSpace(addr))
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return nil, fmt.Errorf("expected HTTPS supervisor addresses")
		}
		pool.peers = append(pool.peers, u)
	}
	return pool, nil
}

func (p *Pool) Select(ctx context.Context, client *http.Client) (*url.URL, error) {
	start := int((p.next.Add(1) - 1) % uint64(len(p.peers)))
	var failures []error
	for i := range p.peers {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		u := p.peers[(i+start)%len(p.peers)]
		req, err := http.NewRequestWithContext(ctx, "GET", u.JoinPath("ping").String(), nil)
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return u, nil
			}
			err = fmt.Errorf("%s: %s", u.Host, resp.Status)
		}
		failures = append(failures, err)
	}
	return nil, fmt.Errorf("no healthy supervisor: %w", errors.Join(failures...))
}

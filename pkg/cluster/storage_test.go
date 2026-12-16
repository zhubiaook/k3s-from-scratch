package cluster

import (
	"context"
	client "go.etcd.io/etcd/client/v3"
	"testing"
	"time"
)

func TestRestart(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for i := range 2 {
		func() {
			store, err := Open(ctx, dir)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			c, err := client.New(client.Config{Endpoints: []string{store.Endpoint}, DialTimeout: 3 * time.Second})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			if i == 0 {
				_, err = c.Put(ctx, "/registry/lab", "blue")
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			resp, err := c.Get(ctx, "/registry/lab")
			if err != nil {
				t.Fatal(err)
			}
			if len(resp.Kvs) != 1 || string(resp.Kvs[0].Value) != "blue" {
				t.Fatal(resp)
			}
		}()
	}
}

func TestExternal(t *testing.T) {
	const endpoint = "http://127.0.0.1:2379"
	s, err := Connect(t.Context(), t.TempDir(), endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Endpoint != endpoint {
		t.Fatalf("unexpected endpoint %s", s.Endpoint)
	}
}

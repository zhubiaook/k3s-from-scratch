package loadbalancer

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFailover(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ping" {
			t.Error(r.URL.Path)
		}
		w.WriteHeader(200)
	})
	a, b := httptest.NewTLSServer(ok), httptest.NewTLSServer(ok)
	defer a.Close()
	defer b.Close()
	pool, err := New(a.URL + "," + b.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := a.Client()
	client.Timeout = time.Second
	for _, want := range []string{a.URL, b.URL} {
		got, err := pool.Select(t.Context(), client)
		if err != nil || got.String() != want {
			t.Fatal(got, err)
		}
	}
	a.Close()
	got, err := pool.Select(t.Context(), client)
	if err != nil || got.String() != b.URL {
		t.Fatal(got, err)
	}
	b.Close()
	if _, err = pool.Select(t.Context(), client); err == nil {
		t.Fatal("accepted a dead pool")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = pool.Select(ctx, client); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRejectPlaintext(t *testing.T) {
	if _, err := New("http://localhost:6443"); err == nil {
		t.Fatal("accepted HTTP")
	}
}

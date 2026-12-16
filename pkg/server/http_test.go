package server

import (
	"k3s-from-scratch/pkg/bootstrap"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status       int
	}{{"GET", "/ping", 200}, {"POST", "/ping", 405}, {"GET", "/missing", 404}} {
		r := httptest.NewRecorder()
		routes("test", bootstrap.State{}, t.TempDir(), nil, "").ServeHTTP(r, httptest.NewRequest(tc.method, tc.path, nil))
		if r.Code != tc.status {
			t.Fatalf("%s %s: %d", tc.method, tc.path, r.Code)
		}
	}
}

func TestAuthentication(t *testing.T) {
	for _, tc := range []struct {
		header string
		status int
	}{{"", 401}, {"Bearer bad", 401}, {"Bearer test", 200}} {
		r := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/v1-k3s/config", nil)
		req.Header.Set("Authorization", tc.header)
		routes("test", bootstrap.State{}, t.TempDir(), nil, "").ServeHTTP(r, req)
		if r.Code != tc.status {
			t.Fatal(r.Code)
		}
	}
}

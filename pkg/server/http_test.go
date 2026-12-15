package server

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status       int
	}{{"GET", "/ping", 200}, {"POST", "/ping", 405}, {"GET", "/missing", 404}} {
		r := httptest.NewRecorder()
		routes().ServeHTTP(r, httptest.NewRequest(tc.method, tc.path, nil))
		if r.Code != tc.status {
			t.Fatalf("%s %s: %d", tc.method, tc.path, r.Code)
		}
	}
}

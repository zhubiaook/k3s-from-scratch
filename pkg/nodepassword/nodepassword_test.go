package nodepassword

import (
	"crypto/rand"
	"testing"
)

func TestRejoin(t *testing.T) {
	dir := t.TempDir()
	password := rand.Text()
	for _, tc := range []struct {
		name, pw string
		ok       bool
	}{
		{"blue", password, true}, {"blue", password, true}, {"blue", rand.Text(), false}, {"../escape", password, false},
	} {
		r := &Registry{Dir: dir}
		if err := r.Ensure(tc.name, tc.pw); (err == nil) != tc.ok {
			t.Fatal(tc.name, err)
		}
	}
}
func TestTunnelCannotCreateIdentity(t *testing.T) {
	registry := &Registry{Dir: t.TempDir()}
	pw := rand.Text()
	if registry.Check("blue", pw) == nil {
		t.Fatal("unregistered tunnel")
	}
	if err := registry.Ensure("blue", pw); err != nil {
		t.Fatal(err)
	}
	if err := registry.Check("blue", pw); err != nil {
		t.Fatal(err)
	}
	if registry.Check("blue", rand.Text()) == nil {
		t.Fatal("wrong credential")
	}
}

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

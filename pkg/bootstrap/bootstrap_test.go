package bootstrap

import "testing"

func TestReload(t *testing.T) {
	dir := t.TempDir()
	first, err := Load(dir, []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	again, err := Load(dir, []byte("a"))
	if err != nil || first != again || first.ID == "" {
		t.Fatal(again, err)
	}
	if _, err := Load(dir, []byte("b")); err == nil {
		t.Fatal("CA change was accepted")
	}
}

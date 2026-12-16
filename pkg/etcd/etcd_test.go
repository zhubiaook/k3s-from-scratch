package etcd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMemberConfig(t *testing.T) {
	if _, err := configuration("", "node", "bad", "x"); err == nil {
		t.Fatal("accepted invalid IP")
	}
	cfg, err := configuration(t.TempDir(), "a", "127.0.0.1", "a=https://127.0.0.1:2380")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.PeerTLSInfo.ClientCertAuth || !cfg.ClientTLSInfo.ClientCertAuth || cfg.ListenClientUrls[0].Host != "127.0.0.1:2379" {
		t.Fatal("unexpected member transport")
	}
}

func TestRestorePreservesExistingDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "db", "etcd"), 0700); err != nil {
		t.Fatal(err)
	}
	err := Restore("missing.db", dir, "restore", "127.0.0.1")
	if err == nil || !strings.Contains(err.Error(), "requires a new directory") {
		t.Fatal(err)
	}
}

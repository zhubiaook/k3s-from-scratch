package etcd

import "testing"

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

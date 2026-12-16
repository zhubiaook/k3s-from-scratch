package deploy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStage(t *testing.T) {
	dir := t.TempDir()
	if err := Stage(dir); err != nil {
		t.Fatal(err)
	}
	user := filepath.Join(dir, "manifests", "custom.yaml")
	if err := os.WriteFile(user, []byte("user"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Stage(dir); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(user); err != nil || string(raw) != "user" {
		t.Fatal("lost user manifest")
	}
	if _, err := os.Stat(filepath.Join(dir, "manifests", "chart", "Chart.yaml")); err != nil {
		t.Fatal(err)
	}
}
